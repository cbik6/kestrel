# Kestrel

**A fast, self-hosted file browser with machine-learning search.**

Kestrel shows your folders exactly as they are on disk and is built for the
documents people actually keep: PDFs, Word, Excel and PowerPoint files, scans
and notes, with photos and videos alongside. Preview a file before you
download it, filter a folder by type, and search by name (or search photos by
what's in them). It runs on your own server with Docker, and your files never
leave it.

> **Status: early development.** The core works (browsing, thumbnails,
> uploads, name search, smart search), but expect rough edges and breaking
> changes until 1.0.

## Features

- **Your folders, as they are.** Kestrel browses the real folder tree. It
  never moves, renames or reorganizes anything on its own.
- **Document previews.** The first page of every PDF (rendered with
  poppler), the preview picture saved inside PowerPoint, Excel, Word and
  OpenDocument files when the app stored one, and thumbnails for photos
  (JPEG, PNG, GIF, WebP, BMP, TIFF, plus HEIC/AVIF through ffmpeg) and
  videos. All generated in the background and cached.
- **A familiar layout.** A New button, a folder tree and Recent on the left,
  search across the top, and a list or grid of files with a details pane.
  Right-click any file for its actions, select with Shift and Ctrl, and drag
  files in from your desktop to upload them. Works on phones too.
- **Look before you download.** PDFs open in the browser's own viewer, text
  and CSV files open in place, and you can step through a folder with the
  arrow keys.
- **Filter by type.** Chips for PDFs, documents, spreadsheets, slides,
  images and media, with counts for the folder you're in.
- **Recent and storage.** See the files changed most recently across the
  whole library, and how much disk space is left.
- **Smart search** with CLIP: describe a photo and Kestrel finds it. Runs
  locally on CPU through ONNX Runtime; no cloud APIs. Searching the text
  inside documents is next on the roadmap.
- **File management:** upload files or whole folders (drag and drop, with a
  choice to replace or keep both when a name is taken), new folder, rename,
  move, delete, download, with Undo for moves and renames. Or set `KESTREL_READ_ONLY=true` to only browse.
- **Efficient:** a single Go binary, a Postgres-backed job queue (no Redis),
  batched indexing, and a light SvelteKit UI that handles folders with
  thousands of files.
- **Safe by default:** every file operation is confined to your library
  folder (Go's `os.Root`, so symlinks can't escape it), CSRF protection,
  hashed session tokens, and untrusted files served in a sandbox.

## Quick start

You need Docker with the Compose plugin.

```sh
git clone https://github.com/cbik6/kestrel.git
cd kestrel
cp .env.example .env
# Edit .env: set LIBRARY_PATH to the folder you want to browse and
# DB_PASSWORD to a long random string.
docker compose up -d --build
```

Open `http://your-server:8080` and create the admin account.

The first start of the ML service downloads the CLIP models (about 600 MB).
Smart search turns on by itself once they're loaded and your photos have been
processed; the footer shows progress.

**File permissions:** Kestrel runs as `PUID:PGID` from `.env` (default
`1000:1000`). Set them to the owner of your files (run `id` on the server)
so uploads and renames work. If you change them later and Kestrel stops
because the thumbnail cache is not writable, the cache volume still belongs
to the old user: remove it (`docker volume rm kestrel_kestrel-cache`) and the
thumbnails are made again.

## Configuration

Set these in `.env` (used by `docker-compose.yml`) or as environment
variables on the server container.

| Variable | Default | Description |
| --- | --- | --- |
| `LIBRARY_PATH` | — | Host folder to browse (compose only). |
| `DB_PASSWORD` | — | Postgres password (compose only). |
| `PUID` / `PGID` | `1000` | User and group Kestrel runs as (compose only). |
| `KESTREL_PORT` | `8080` | Host port for the web UI (compose only). |
| `KESTREL_DATABASE_URL` | — | Postgres connection string. Leave it out to use the standard `PGHOST`, `PGUSER`, `PGPASSWORD`, `PGDATABASE` variables, as `docker-compose.yml` does. |
| `KESTREL_LIBRARY` | `/data` | Folder Kestrel serves, inside the container. |
| `KESTREL_CACHE` | `/cache` | Thumbnail cache. |
| `KESTREL_ML_URL` | empty | ML service URL. Empty turns ML off. |
| `KESTREL_READ_ONLY` | `false` | Block uploads, renames and deletes. |
| `KESTREL_SCAN_INTERVAL` | `6h` | Full rescan period; `0` scans only at startup. |
| `KESTREL_WORKERS` | CPU count | Background thumbnail/ML workers. |
| `KESTREL_MAX_UPLOAD` | no limit | Largest upload request, e.g. `500M` or `20G`. |
| `KESTREL_ADDR` | `:8080` | Listen address inside the container. |

ML service (`kestrel-ml`): `CLIP_TEXT_MODEL`, `CLIP_VISION_MODEL`,
`MODEL_CACHE`, and `ML_THREADS` (ONNX Runtime threads; `0` = automatic).
The database expects 512-dimension embeddings (CLIP ViT-B/32).

Kestrel serves plain HTTP. To reach it from outside your network, put it
behind a reverse proxy with HTTPS (Caddy, Traefik, nginx) or a VPN.

## API

The web UI uses a JSON API under `/api`, with a session cookie from
`POST /api/auth/login`. Every error, including 404 and 405, is
`{"error": "message"}`. An entry is `{name, path, isDir, size, modTime, kind,
mime?, thumb?, score?}`; the library root is the path `""`.

| Request | Response |
| --- | --- |
| `GET /api/files?path=` | `{path, entries}`, read from disk. |
| `GET /api/files/raw?path=&download=1` | The file (Range and HEAD supported). |
| `GET /api/files/thumb?path=&size=` | A JPEG thumbnail; `size` is `sm` or `lg`. |
| `GET /api/recent?limit=` | `{entries}`: files only, newest first (default 50, at most 200). |
| `GET /api/search?q=&mode=` | `{entries, truncated}`; `mode` is `name` or `smart`. Smart results carry `score` (cosine similarity, 0 to 1), best first; matches below 0.2 are left out. |
| `GET /api/stats` | `{files, folders, bytes, diskTotal, diskFree, embedded, pendingThumbs, pendingEmbeds, scanning, mlState, mlAvailable}`. `mlState` is `off`, `loading`, `down` or `ok`. |
| `POST /api/files/mkdir` `{path}` | The new entry. |
| `POST /api/files/rename` `{from, to}` | The entry at its new path. Also moves into another existing folder; the index, embeddings and thumbnails follow. |
| `POST /api/files/upload?dir=&overwrite=1` | Multipart. `{files, conflicts}`: the entries saved, and the names skipped because they were taken (`overwrite=1` replaces them instead). |
| `DELETE /api/files?path=` | 204. Permanent, and recursive for folders. |
| `POST /api/index/rescan` | 202 (admin only). |

## How it works

```
docker compose
├── kestrel      Go: API, web UI, library scanner, thumbnail and ML job workers
├── kestrel-ml   Python + ONNX Runtime: CLIP text and image embeddings (optional)
└── database     Postgres with pgvector: file index, embeddings, job queue
```

1. The **scanner** walks the library at startup and every
   `KESTREL_SCAN_INTERVAL`, writing files to Postgres in batches of 1,000.
   Changes made through Kestrel are indexed immediately.
2. New or changed files get **jobs** in a Postgres queue
   (`FOR UPDATE SKIP LOCKED`). Workers make thumbnails (images, videos, PDF
   first pages, Office previews), then send photo and video thumbnails to the
   ML service for a CLIP embedding.
3. **Smart search** embeds your query with the same model and finds the
   nearest images with pgvector's HNSW index.

Folder listings are read straight from disk, so they're always current, even
between scans.

## Development

Requirements: Go 1.26+, Node 24+, Python 3.12+, Docker (for Postgres).

```sh
# Postgres with pgvector
docker run -d --name kestrel-db -p 5432:5432 \
  -e POSTGRES_USER=kestrel -e POSTGRES_PASSWORD=kestrel -e POSTGRES_DB=kestrel \
  pgvector/pgvector:pg17

# ML service (optional)
cd ml && python -m venv .venv && . .venv/bin/activate
pip install -r requirements.txt
MODEL_CACHE=./models uvicorn app.main:app --port 3003

# Go server
cd server
KESTREL_DATABASE_URL=postgres://kestrel:kestrel@localhost:5432/kestrel \
KESTREL_LIBRARY=/path/to/test/files KESTREL_CACHE=./cache \
KESTREL_ML_URL=http://localhost:3003 \
go run ./cmd/kestrel

# Web UI with hot reload (proxies /api to :8080)
cd web && npm install && npm run dev
```

Tests: `go test ./...` in `server/`, `npm run check` in `web/`, and
`python -m tests.smoke_test` in `ml/` (downloads the models).

### Layout

```
server/            Go module
  cmd/kestrel/     entry point
  internal/api/    HTTP handlers, auth, web UI serving
  internal/db/     connection and SQL migrations
  internal/indexer library scanner
  internal/jobs/   Postgres job queue and workers
  internal/library safe filesystem access (os.Root)
  internal/ml/     ML service client
  internal/thumbs/ thumbnail generation and cache
web/               SvelteKit UI (static, embedded in the Go binary)
ml/                Python ML service
```

## Roadmap

- Face detection and grouping
- Live file watching (inotify) between scans
- Multiple users and per-folder permissions
- Share links
- Text and meaning search inside documents (PDF and Office text, OCR for scans)
- Rendered previews for Office files saved without a preview picture
- Trash instead of permanent delete
- Login rate limiting
- Prebuilt images on GHCR, GPU builds of the ML service

## License

Copyright (C) 2026 Clark Bikman

Kestrel is free software, licensed under the
[GNU Affero General Public License v3.0](LICENSE). You can use, modify and
share it; if you run a modified version as a network service, you must make
its source code available to the people who use it.
