"""End-to-end test against a running Kestrel stack (docker compose).

    python e2e/e2e_test.py prepare <library-dir>          create test files
    python e2e/e2e_test.py run <library-dir> [base-url]   exercise the API

`run` expects the stack from docker-compose.yml to be up with LIBRARY_PATH
pointing at <library-dir>, and must be started from the repository root
(it uses `docker compose exec` to create a test video with the server's
ffmpeg).
"""

from __future__ import annotations

import io
import os
import subprocess
import sys
import time
import zipfile
from datetime import datetime
from pathlib import Path

import httpx
from PIL import Image, ImageDraw

PASSWORD = "correct-horse-battery"


# ---------------------------------------------------------------- fixtures


def shape_image(color: str, shape: str, mode: str = "RGB") -> Image.Image:
    bg = (0, 0, 0, 0) if mode == "RGBA" else "white"
    img = Image.new(mode, (640, 480), bg)
    d = ImageDraw.Draw(img)
    box = (170, 90, 470, 390)
    if shape == "circle":
        d.ellipse(box, fill=color)
    elif shape == "square":
        d.rectangle(box, fill=color)
    else:
        d.polygon([(320, 90), (470, 390), (170, 390)], fill=color)
    return img


def encode(img: Image.Image, fmt: str = "JPEG") -> bytes:
    buf = io.BytesIO()
    img.save(buf, fmt)
    return buf.getvalue()


def prepare(root: Path) -> None:
    (root / "photos" / "nested").mkdir(parents=True, exist_ok=True)
    (root / "videos").mkdir(exist_ok=True)
    (root / "docs").mkdir(exist_ok=True)
    shape_image("red", "circle").save(root / "photos" / "red-circle.jpg")
    shape_image("blue", "square").save(root / "photos" / "blue-square.jpg")
    # Transparent PNG: exercises flattening onto white.
    shape_image("green", "triangle", "RGBA").save(root / "photos" / "nested" / "green-triangle.png")
    (root / "docs" / "readme.txt").write_text("hello kestrel\n")
    # A one-page PDF (Pillow writes PDFs), a presentation that carries a saved
    # preview picture, and a Word file saved without one.
    shape_image("orange", "square").save(root / "docs" / "report.pdf", "PDF", resolution=72)
    with zipfile.ZipFile(root / "docs" / "deck.pptx", "w") as z:
        z.writestr("[Content_Types].xml", "<Types/>")
        z.writestr("docProps/thumbnail.jpeg", encode(shape_image("navy", "square").resize((256, 192))))
    with zipfile.ZipFile(root / "docs" / "letter.docx", "w") as z:
        z.writestr("[Content_Types].xml", "<Types/>")
        z.writestr("word/document.xml", "<w:document/>")
    (root / ".hidden-file").write_text("not indexed\n")
    print(f"test library created in {root}")


# ---------------------------------------------------------------- helpers


def step(name: str) -> None:
    print(f"--> {name}", flush=True)


def check(cond: object, msg: str) -> None:
    if not cond:
        raise AssertionError(msg)


def expect(r: httpx.Response, status: int) -> httpx.Response:
    check(r.status_code == status, f"{r.request.method} {r.request.url}: got {r.status_code}, want {status}: {r.text[:300]}")
    return r


def wait_for(fn, timeout: float, what: str, interval: float = 2):
    deadline = time.time() + timeout
    last = None
    while True:
        try:
            last = fn()
            if last:
                return last
        except (httpx.HTTPError, AssertionError, KeyError, ValueError) as exc:
            last = exc
        if time.time() > deadline:
            raise AssertionError(f"timed out after {timeout:.0f}s waiting for {what} (last: {last!r})")
        time.sleep(interval)


def names(c: httpx.Client, path: str) -> set[str]:
    r = expect(c.get("/api/files", params={"path": path}), 200)
    return {e["name"] for e in r.json()["entries"]}


def assert_jpeg(r: httpx.Response, max_side: int) -> Image.Image:
    check(r.headers["content-type"] == "image/jpeg", f"thumbnail content-type {r.headers['content-type']}")
    img = Image.open(io.BytesIO(r.content))
    check(img.format == "JPEG", "thumbnail is not a JPEG")
    check(max(img.size) <= max_side, f"thumbnail is {img.size}, want at most {max_side}px")
    return img


def expect_error(r: httpx.Response, status: int) -> str:
    """Every error is JSON of the form {"error": "..."}."""
    expect(r, status)
    check(r.headers.get("content-type") == "application/json", f"{r.request.url}: error is not JSON: {r.text[:200]}")
    msg = r.json().get("error")
    check(isinstance(msg, str) and msg, f"{r.request.url}: no error message in {r.text[:200]}")
    return msg


# ---------------------------------------------------------------- the test


def run(library: Path, base: str) -> None:
    c = httpx.Client(base_url=base, timeout=60)

    step("server comes up")
    wait_for(lambda: c.get("/api/health").status_code == 200, 300, "/api/health")

    step("first run asks for setup")
    status = expect(c.get("/api/auth/status"), 200).json()
    check(status["setupRequired"] and status["user"] is None, f"unexpected status {status}")
    check(status["mlEnabled"], "ML should be enabled in docker-compose")
    expect(c.get("/api/files"), 401)

    step("setup validates input and creates the admin")
    expect(c.post("/api/auth/setup", json={"username": "admin", "password": "short"}), 400)
    user = expect(c.post("/api/auth/setup", json={"username": "admin", "password": PASSWORD}), 200).json()
    check(user["isAdmin"], "first user should be admin")
    check("kestrel_session" in c.cookies, "no session cookie after setup")
    expect(httpx.post(f"{base}/api/auth/setup", json={"username": "x", "password": PASSWORD}), 409)

    step("cross-site requests are rejected")
    expect_error(
        c.post(
            "/api/files/mkdir",
            json={"path": "csrf"},
            headers={"Origin": "http://evil.example", "Sec-Fetch-Site": "cross-site"},
        ),
        403,
    )
    check(not (library / "csrf").exists(), "cross-site mkdir created a folder")

    step("errors are JSON")
    expect_error(c.get("/api/no-such-endpoint"), 404)
    expect_error(c.put("/api/files/mkdir", json={"path": "x"}), 405)
    expect_error(c.get("/api/files", params={"path": "no-such-folder"}), 404)
    expect_error(c.get("/api/files/raw", params={"path": "docs/readme.txt/x"}), 400)

    step("browse folders")
    check({"photos", "videos", "docs"} <= names(c, ""), "root listing is missing folders")
    check({"red-circle.jpg", "blue-square.jpg", "nested"} <= names(c, "photos"), "photos listing incomplete")
    expect(c.get("/api/files", params={"path": "../../etc"}), 404)  # cleaned to library/etc
    expect(c.get("/api/files", params={"path": "docs/readme.txt"}), 400)

    step("download with range requests")
    raw = expect(c.get("/api/files/raw", params={"path": "photos/red-circle.jpg"}), 200)
    check(raw.content == (library / "photos" / "red-circle.jpg").read_bytes(), "downloaded bytes differ")
    check("sandbox" in raw.headers.get("content-security-policy", ""), "raw files must be sandboxed")
    part = expect(
        c.get("/api/files/raw", params={"path": "photos/red-circle.jpg"}, headers={"Range": "bytes=0-9"}), 206
    )
    check(len(part.content) == 10, "range request returned the wrong length")
    check(
        "inline" in raw.headers.get("content-disposition", "") and "red-circle.jpg" in raw.headers["content-disposition"],
        f"a file opened in the browser should carry its name: {raw.headers.get('content-disposition')}",
    )
    head = expect(c.head("/api/files/raw", params={"path": "photos/red-circle.jpg"}), 200)
    check(int(head.headers["content-length"]) == len(raw.content), "HEAD reports the wrong size")

    step("image thumbnails")
    assert_jpeg(expect(c.get("/api/files/thumb", params={"path": "photos/red-circle.jpg"}), 200), 360)
    triangle = assert_jpeg(
        expect(c.get("/api/files/thumb", params={"path": "photos/nested/green-triangle.png", "size": "lg"}), 200),
        1600,
    )
    check(min(triangle.convert("RGB").getpixel((5, 5))) >= 250, "transparent areas should be flattened onto white")
    expect(c.get("/api/files/thumb", params={"path": "docs/readme.txt"}), 404)

    step("document thumbnails (PDF first page, Office saved preview)")
    docs = {e["name"]: e for e in expect(c.get("/api/files", params={"path": "docs"}), 200).json()["entries"]}
    check(docs["report.pdf"].get("thumb") and docs["deck.pptx"].get("thumb"), f"documents not marked thumb: {docs}")
    check(not docs["readme.txt"].get("thumb"), "plain text should not be marked thumb")
    assert_jpeg(expect(c.get("/api/files/thumb", params={"path": "docs/report.pdf"}), 200), 360)
    assert_jpeg(expect(c.get("/api/files/thumb", params={"path": "docs/report.pdf", "size": "lg"}), 200), 1600)
    assert_jpeg(expect(c.get("/api/files/thumb", params={"path": "docs/deck.pptx"}), 200), 360)
    expect(c.get("/api/files/thumb", params={"path": "docs/letter.docx"}), 404)
    expect(c.get("/api/files/thumb", params={"path": "photos/red-circle.jpg", "size": "huge"}), 400)

    step("video thumbnails (test clip made with the container's ffmpeg)")
    subprocess.run(
        [
            "docker", "compose", "exec", "-T", "kestrel",
            "ffmpeg", "-loglevel", "error", "-y", "-f", "lavfi",
            "-i", "testsrc=duration=3:size=320x240:rate=10",
            "-c:v", "mpeg4", "/data/videos/clip.mp4",
        ],
        check=True,
    )
    assert_jpeg(expect(c.get("/api/files/thumb", params={"path": "videos/clip.mp4"}), 200), 360)

    step("upload")
    purple = encode(shape_image("purple", "circle"))
    up = expect(
        c.post("/api/files/upload", params={"dir": "photos"}, files={"file": ("uploaded.jpg", purple, "image/jpeg")}),
        200,
    ).json()
    check(up["files"][0]["path"] == "photos/uploaded.jpg" and up["conflicts"] == [], f"unexpected upload result {up}")
    check((library / "photos" / "uploaded.jpg").read_bytes() == purple, "uploaded bytes differ on disk")

    step("upload: a name clash is reported and the rest of the batch is saved")
    # The clashing file is larger than the 256 KB a server may leave unread,
    # so this also checks that its data is skipped properly.
    filler = os.urandom(1 << 20)
    up = expect(
        c.post(
            "/api/files/upload",
            params={"dir": "photos"},
            files=[
                ("file", ("batch-1.txt", b"one", "text/plain")),
                ("file", ("uploaded.jpg", filler, "image/jpeg")),
                ("file", ("batch-2.txt", b"two", "text/plain")),
            ],
        ),
        200,
    ).json()
    check(
        [e["path"] for e in up["files"]] == ["photos/batch-1.txt", "photos/batch-2.txt"],
        f"files after the clash were not saved: {up}",
    )
    check(up["conflicts"] == ["uploaded.jpg"], f"clash not reported: {up}")
    check((library / "photos" / "uploaded.jpg").read_bytes() == purple, "a clashing upload replaced the file")
    check((library / "photos" / "batch-2.txt").read_bytes() == b"two", "batch file has the wrong contents")
    up = expect(
        c.post(
            "/api/files/upload",
            params={"dir": "photos", "overwrite": "1"},
            files={"file": ("uploaded.jpg", purple + b"\0", "image/jpeg")},
        ),
        200,
    ).json()
    check(len(up["files"]) == 1 and up["conflicts"] == [], f"overwrite=1 should replace the file: {up}")
    check((library / "photos" / "uploaded.jpg").read_bytes() == purple + b"\0", "overwrite did not replace the file")
    check(not any(p.name.endswith(".kestrel-upload") for p in (library / "photos").iterdir()), "temp upload file left behind")
    expect_error(c.post("/api/files/upload", params={"dir": "no-such-folder"}, files={"file": ("a.txt", b"a")}), 404)
    for name in ("batch-1.txt", "batch-2.txt"):
        expect(c.delete("/api/files", params={"path": f"photos/{name}"}), 204)

    step("new folder, rename, delete")
    expect(c.post("/api/files/mkdir", json={"path": "photos/tmp"}), 200)
    expect(c.post("/api/files/mkdir", json={"path": "photos/tmp"}), 409)
    expect(c.post("/api/files/rename", json={"from": "photos/tmp", "to": "photos/tmp2"}), 200)
    expect(c.post("/api/files/rename", json={"from": "photos/tmp2", "to": "photos/tmp2/inside"}), 400)
    expect(c.post("/api/files/rename", json={"from": "photos/tmp2", "to": "photos/blue-square.jpg"}), 409)
    expect(c.delete("/api/files", params={"path": "photos/tmp2"}), 204)
    check("tmp2" not in names(c, "photos") and not (library / "photos" / "tmp2").exists(), "folder not deleted")
    expect(c.delete("/api/files", params={"path": ""}), 400)
    # Renaming something to its own name does nothing.
    same = expect(c.post("/api/files/rename", json={"from": "photos/uploaded.jpg", "to": "photos/uploaded.jpg"}), 200).json()
    check(same["path"] == "photos/uploaded.jpg", f"same-name rename returned {same}")

    step("move a file into a sub-folder and back")
    moved = expect(
        c.post("/api/files/rename", json={"from": "photos/uploaded.jpg", "to": "photos/nested/uploaded.jpg"}), 200
    ).json()
    check(moved["path"] == "photos/nested/uploaded.jpg" and not moved["isDir"], f"unexpected move result {moved}")
    check("uploaded.jpg" in names(c, "photos/nested"), "moved file is not listed in the target folder")
    check("uploaded.jpg" not in names(c, "photos"), "moved file is still listed in the source folder")
    check((library / "photos" / "nested" / "uploaded.jpg").exists(), "moved file is not on disk in the target folder")
    assert_jpeg(expect(c.get("/api/files/thumb", params={"path": "photos/nested/uploaded.jpg"}), 200), 360)
    expect_error(c.post("/api/files/rename", json={"from": "photos/nested/uploaded.jpg", "to": "no-such/uploaded.jpg"}), 404)
    expect(c.post("/api/files/rename", json={"from": "photos/nested/uploaded.jpg", "to": "photos/uploaded.jpg"}), 200)
    check("uploaded.jpg" in names(c, "photos"), "file is not back in the source folder")
    check("uploaded.jpg" not in names(c, "photos/nested"), "file is still in the target folder after moving back")

    step("move a folder into a sibling folder and back")
    expect(c.post("/api/files/mkdir", json={"path": "moving"}), 200)
    expect(
        c.post("/api/files/upload", params={"dir": "moving"}, files={"file": ("inside.jpg", purple, "image/jpeg")}), 200
    )
    moved = expect(c.post("/api/files/rename", json={"from": "moving", "to": "docs/moving"}), 200).json()
    check(moved["path"] == "docs/moving" and moved["isDir"], f"unexpected folder move result {moved}")
    check("moving" in names(c, "docs") and "moving" not in names(c, ""), "folder was not moved into its sibling")
    check(names(c, "docs/moving") == {"inside.jpg"}, "the moved folder lost its contents")
    # The index follows the move (files moved through the API are indexed at once).
    found_inside = [e["path"] for e in expect(c.get("/api/search", params={"q": "inside.jpg"}), 200).json()["entries"]]
    check(found_inside == ["docs/moving/inside.jpg"], f"index after a folder move: {found_inside}")
    expect(c.post("/api/files/rename", json={"from": "docs/moving", "to": "moving"}), 200)
    check("moving" in names(c, "") and "moving" not in names(c, "docs"), "folder was not moved back")
    check(names(c, "moving") == {"inside.jpg"}, "the folder lost its contents on the way back")
    found_inside = [e["path"] for e in expect(c.get("/api/search", params={"q": "inside.jpg"}), 200).json()["entries"]]
    check(found_inside == ["moving/inside.jpg"], f"index after moving the folder back: {found_inside}")
    expect(c.delete("/api/files", params={"path": "moving"}), 204)

    step("rescan and name search")
    expect(c.post("/api/index/rescan"), 202)

    def found(q: str) -> list[str]:
        r = expect(c.get("/api/search", params={"q": q}), 200)
        return [e["path"] for e in r.json()["entries"]]

    wait_for(lambda: "videos/clip.mp4" in found("clip"), 60, "the rescan to index the video")
    check("photos/red-circle.jpg" in found("CIRCLE"), "name search should be case-insensitive")
    check(found("hidden") == [], "hidden files must not be indexed")
    check(found("100%") == [], "LIKE wildcards must be escaped")
    res = expect(c.get("/api/search", params={"q": "circle"}), 200).json()
    check(res["truncated"] is False, f"a short result list must not be marked truncated: {res}")
    check(all("score" not in e for e in res["entries"]), "name search results have no score")
    check(expect(c.get("/api/search", params={"q": ""}), 200).json() == {"entries": [], "truncated": False}, "empty query")

    step("recent files")
    recent = expect(c.get("/api/recent"), 200).json()["entries"]
    check(recent and not any(e["isDir"] for e in recent), f"recent should list files only: {recent}")
    times = [datetime.fromisoformat(e["modTime"]) for e in recent]
    check(times == sorted(times, reverse=True), f"recent is not ordered newest first: {times}")
    check({"photos/uploaded.jpg", "videos/clip.mp4"} <= {e["path"] for e in recent}, "recent is missing new files")
    check(all(e.get("thumb") for e in recent if e["kind"] == "image"), "recent images should be marked thumb")
    check(len(expect(c.get("/api/recent", params={"limit": 2}), 200).json()["entries"]) == 2, "recent ignores limit")
    expect(c.get("/api/recent", params={"limit": 100000}), 200)  # capped at 200
    expect_error(c.get("/api/recent", params={"limit": "many"}), 400)

    step("stats")
    s = expect(c.get("/api/stats"), 200).json()
    on_disk = sum(p.stat().st_size for p in library.rglob("*") if p.is_file() and not p.name.startswith("."))
    check(s["bytes"] == on_disk, f"stats bytes is {s['bytes']}, the indexed files take {on_disk}")
    check(s["mlState"] in ("loading", "down", "ok"), f"unexpected mlState {s['mlState']!r} with ML configured")
    check(s["mlAvailable"] == (s["mlState"] == "ok"), f"mlAvailable and mlState disagree: {s}")
    check(s["mlState"] == "ok" or s["pendingEmbeds"] == 0, f"pendingEmbeds must be 0 until ML is ready: {s}")
    check(s["diskTotal"] >= s["diskFree"] > 0, f"disk space not reported: {s}")

    step("background thumbnails and ML embeddings finish (first run downloads the models)")
    started = time.time()

    def ml_done():
        s = expect(c.get("/api/stats"), 200).json()
        print(f"    {time.time() - started:4.0f}s  {s}", flush=True)
        return s if (
            s["mlState"] == "ok" and s["pendingThumbs"] == 0 and s["pendingEmbeds"] == 0 and s["embedded"] >= 5
        ) else None

    stats = wait_for(ml_done, 1500, "thumbnails and embeddings", interval=15)
    check(stats["files"] >= 6, f"expected at least 6 indexed files: {stats}")

    step("smart search ranks by content")
    smart = expect(c.get("/api/search", params={"q": "a red circle", "mode": "smart"}), 200).json()
    hits = [e["path"] for e in smart["entries"]]
    scores = [e["score"] for e in smart["entries"]]
    print(f"    results: {list(zip(hits, scores))}")
    check(smart["truncated"] is False, "smart search over a handful of files must not be truncated")
    check(hits and hits[0] == "photos/red-circle.jpg", f"the red circle should be the best match: {hits}")
    check(all(0.2 <= x <= 1 for x in scores), f"scores must be between 0.2 and 1: {scores}")
    check(scores == sorted(scores, reverse=True), f"smart results must be in score order: {scores}")
    if "photos/blue-square.jpg" in hits:
        check(hits.index("photos/red-circle.jpg") < hits.index("photos/blue-square.jpg"), "red circle should outrank blue square")

    step("sign out and back in")
    expect(c.post("/api/auth/logout"), 204)
    expect(c.get("/api/files"), 401)
    expect(c.post("/api/auth/login", json={"username": "admin", "password": "wrong-password"}), 401)
    expect(c.post("/api/auth/login", json={"username": "admin", "password": PASSWORD}), 200)
    expect(c.get("/api/files"), 200)

    step("web UI is served")
    page = expect(c.get("/some/client/route"), 200)
    check("<html" in page.text.lower() and "/_app/" in page.text, "app shell not served for client routes")
    expect_error(c.get("/_app/immutable/no-such-chunk.js"), 404)

    print("\nEnd-to-end test passed")


def main() -> int:
    if len(sys.argv) >= 3 and sys.argv[1] == "prepare":
        prepare(Path(sys.argv[2]))
        return 0
    if len(sys.argv) >= 3 and sys.argv[1] == "run":
        run(Path(sys.argv[2]), sys.argv[3] if len(sys.argv) > 3 else "http://localhost:8080")
        return 0
    print(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(main())
