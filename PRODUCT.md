# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Self-hosters of every size: a person or household running a home server, and
small teams or offices sharing a NAS. They keep everyday documents there:
PDFs, Word, Excel and PowerPoint files, scans, notes, plus some photos and
video. They open Kestrel on a desktop browser most of the time and on a phone
when they need one file quickly.

## Product Purpose

Kestrel is an open-source, self-hosted file browser for the files people
already have. It shows folders exactly as they are on disk and makes four
jobs fast: finding a file, previewing it without downloading, organizing
folders (upload, new folder, rename, move, delete), and sharing a file or
folder with someone. Success is opening Kestrel and getting to the right
document in seconds.

## Positioning

Machine-learning search over what is inside documents, running entirely on
the user's own server: search by name, by the words in a PDF or Office file,
and by meaning ("lease renewal terms"), with no cloud service. It never
reorganizes or imports files; the folder tree on disk is the source of truth.
Photo search by content exists but is secondary to documents.

## Operating Context

- Runs with Docker Compose: Go server (API, embedded web UI, scanner, job
  workers), optional Python ML service, Postgres with pgvector.
- The library is a mounted folder; changes made outside Kestrel appear after
  the next scan (default every 6 hours) or a manual rescan.
- Usually reached over a LAN or behind the user's reverse proxy or VPN.
- Folders can hold thousands of files; listings must stay fast.

## Capabilities and Constraints

- Built: folder browsing in a familiar cloud-drive layout (New button, folder
  tree, Recent, list and grid, details pane, context menus, multi-select),
  single admin account (first-run setup), upload of files and folders with
  drag and drop and conflict handling, new folder, rename, move, delete with
  Undo where possible, download, live name search, filter by file type,
  storage readout, thumbnails for images, videos, PDFs (first page) and
  Office/ODF files that carry a saved preview, in-browser PDF, text and CSV
  viewing, CLIP smart search over images, read-only mode, background indexing
  with progress.
- Direction confirmed: ML focuses on document contents first (text inside
  PDFs and Office files, meaning-based search).
- Not built yet: search inside documents, rendered previews for Office files
  saved without one, share links, multiple users and permissions,
  trash.
- Web UI: SvelteKit 3 static SPA embedded in the Go binary.

## Brand Commitments

- Name: Kestrel. "Kestrel" is also the name of Microsoft's ASP.NET Core web
  server, so the product is described as "a self-hosted file browser" next to
  the name.
- License: AGPL-3.0.

## Evidence on Hand

No users, testimonials, benchmarks or screenshots exist yet. Do not
fabricate any.

## Product Principles

1. The disk is the truth: show real folders, never reorganize behind the
   user's back.
2. Finding beats browsing: search (name, content, meaning) is always one
   keystroke away.
3. Look before you download: previews should answer "is this the right file?"
4. Self-hosted means private and light: no cloud calls, modest hardware.
5. Documents first, media second.
