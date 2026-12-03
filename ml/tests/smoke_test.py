"""End-to-end check of the ML service: loads the real models (downloading
them on first run) and confirms that text and image embeddings line up.

Run from ml/:  python -m tests.smoke_test
"""

import io
import sys
import time

import numpy as np
from fastapi.testclient import TestClient
from PIL import Image, ImageDraw

from app.main import app, models


def jpeg(color: str, shape: str) -> bytes:
    img = Image.new("RGB", (320, 320), "white")
    draw = ImageDraw.Draw(img)
    if shape == "circle":
        draw.ellipse((40, 40, 280, 280), fill=color)
    else:
        draw.rectangle((40, 40, 280, 280), fill=color)
    buf = io.BytesIO()
    img.save(buf, "JPEG")
    return buf.getvalue()


def main() -> int:
    with TestClient(app) as client:
        deadline = time.time() + 900
        while not models.ready.is_set():
            if models.error:
                print("model load failed:", models.error)
                return 1
            if time.time() > deadline:
                print("timed out waiting for models")
                return 1
            time.sleep(2)

        assert client.get("/health").status_code == 200

        def embed_text(text: str) -> np.ndarray:
            r = client.post("/embed/text", json={"text": text})
            assert r.status_code == 200, r.text
            return np.array(r.json()["embedding"])

        def embed_image(data: bytes) -> np.ndarray:
            r = client.post("/embed/image", content=data, headers={"Content-Type": "image/jpeg"})
            assert r.status_code == 200, r.text
            return np.array(r.json()["embedding"])

        red = embed_image(jpeg("red", "circle"))
        blue = embed_image(jpeg("blue", "square"))
        assert red.shape == (512,), red.shape
        assert abs(np.linalg.norm(red) - 1) < 1e-3

        q = embed_text("a red circle")
        print(f"'a red circle' vs red circle: {q @ red:.3f}, vs blue square: {q @ blue:.3f}")
        assert q @ red > q @ blue, "text and image embeddings don't line up"

        assert client.post("/embed/image", content=b"not an image").status_code == 400
        print("ML smoke test passed")
        return 0


if __name__ == "__main__":
    sys.exit(main())
