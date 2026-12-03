"""Kestrel ML service.

Turns images and search text into CLIP embeddings so Kestrel can search
photos and videos by what is in them. Models run on ONNX Runtime through
fastembed, so there is no PyTorch in the image.
"""

from __future__ import annotations

import io
import logging
import os
import threading
from contextlib import asynccontextmanager

import numpy as np
from fastapi import FastAPI, HTTPException, Request
from fastapi.responses import JSONResponse
from PIL import Image, UnidentifiedImageError
from pydantic import BaseModel, Field
from starlette.concurrency import run_in_threadpool

TEXT_MODEL = os.getenv("CLIP_TEXT_MODEL", "Qdrant/clip-ViT-B-32-text")
VISION_MODEL = os.getenv("CLIP_VISION_MODEL", "Qdrant/clip-ViT-B-32-vision")
CACHE_DIR = os.getenv("MODEL_CACHE", "/cache/models")
THREADS = int(os.getenv("ML_THREADS", "0")) or None  # None lets ONNX Runtime decide
MAX_IMAGE_BYTES = 20 * 1024 * 1024

log = logging.getLogger("kestrel-ml")
logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")


class Models:
    """Loads the models in the background so /health answers right away."""

    def __init__(self) -> None:
        self.text = None
        self.vision = None
        self.error: str | None = None
        self.ready = threading.Event()

    def load(self) -> None:
        try:
            # Imported here so the server starts even while fastembed warms up.
            from fastembed import ImageEmbedding, TextEmbedding

            log.info("loading %s and %s (first start downloads them)", TEXT_MODEL, VISION_MODEL)
            self.text = TextEmbedding(model_name=TEXT_MODEL, cache_dir=CACHE_DIR, threads=THREADS)
            self.vision = ImageEmbedding(model_name=VISION_MODEL, cache_dir=CACHE_DIR, threads=THREADS)
            self.ready.set()
            log.info("models ready")
        except Exception as exc:  # noqa: BLE001 - surface any load failure via /health
            self.error = str(exc)
            log.exception("failed to load models")


models = Models()


@asynccontextmanager
async def lifespan(_: FastAPI):
    threading.Thread(target=models.load, name="model-loader", daemon=True).start()
    yield


app = FastAPI(title="Kestrel ML", version="0.1.0", lifespan=lifespan)


def require_models() -> None:
    if not models.ready.is_set():
        raise HTTPException(503, models.error or "models are still loading")


def normalize(vec: np.ndarray) -> list[float]:
    vec = np.asarray(vec, dtype=np.float32)
    norm = float(np.linalg.norm(vec))
    if norm > 0:
        vec = vec / norm
    return vec.tolist()


@app.get("/health")
def health() -> JSONResponse:
    if models.ready.is_set():
        return JSONResponse({"status": "ok", "text_model": TEXT_MODEL, "vision_model": VISION_MODEL})
    status = "error" if models.error else "loading"
    return JSONResponse({"status": status, "error": models.error}, status_code=503)


class TextRequest(BaseModel):
    text: str = Field(min_length=1, max_length=1000)


# Plain `def` endpoints run in FastAPI's thread pool, so inference doesn't
# block the event loop. ONNX Runtime sessions are safe to share across threads.
@app.post("/embed/text")
def embed_text(req: TextRequest) -> dict:
    require_models()
    vec = next(iter(models.text.embed([req.text])))
    return {"embedding": normalize(vec), "model": TEXT_MODEL}


@app.post("/embed/image")
async def embed_image(request: Request) -> dict:
    require_models()
    body = await request.body()
    if not body:
        raise HTTPException(400, "empty body; send the image bytes")
    if len(body) > MAX_IMAGE_BYTES:
        raise HTTPException(413, "image too large")
    try:
        img = Image.open(io.BytesIO(body))
        img.load()
        img = img.convert("RGB")
    except (UnidentifiedImageError, OSError) as exc:
        raise HTTPException(400, f"not a readable image: {exc}") from exc

    vec = await run_in_threadpool(lambda: next(iter(models.vision.embed([img]))))
    return {"embedding": normalize(vec), "model": VISION_MODEL}
