package library

import (
	"mime"
	"path"
	"strings"
)

// File kinds the UI and the background jobs care about.
const (
	KindFolder   = "folder"
	KindImage    = "image"
	KindVideo    = "video"
	KindAudio    = "audio"
	KindDocument = "document"
	KindArchive  = "archive"
	KindOther    = "other"
)

var kindsByExt = map[string]string{
	".jpg": KindImage, ".jpeg": KindImage, ".png": KindImage, ".gif": KindImage,
	".webp": KindImage, ".bmp": KindImage, ".tif": KindImage, ".tiff": KindImage,
	".heic": KindImage, ".heif": KindImage, ".avif": KindImage,

	".mp4": KindVideo, ".m4v": KindVideo, ".mov": KindVideo, ".mkv": KindVideo,
	".webm": KindVideo, ".avi": KindVideo, ".mts": KindVideo, ".m2ts": KindVideo,
	".3gp": KindVideo, ".wmv": KindVideo,

	".mp3": KindAudio, ".flac": KindAudio, ".wav": KindAudio, ".m4a": KindAudio,
	".ogg": KindAudio, ".opus": KindAudio, ".aac": KindAudio,

	".pdf": KindDocument, ".txt": KindDocument, ".md": KindDocument, ".rtf": KindDocument,
	".doc": KindDocument, ".docx": KindDocument, ".odt": KindDocument,
	".xls": KindDocument, ".xlsx": KindDocument, ".ods": KindDocument, ".csv": KindDocument,
	".ppt": KindDocument, ".pptx": KindDocument, ".odp": KindDocument,

	".zip": KindArchive, ".tar": KindArchive, ".gz": KindArchive, ".tgz": KindArchive,
	".7z": KindArchive, ".rar": KindArchive, ".xz": KindArchive, ".zst": KindArchive,
}

// KindOf guesses a file's kind and MIME type from its extension. It never
// reads the file, so it stays cheap enough for scanning millions of files.
func KindOf(name string) (kind, mimeType string) {
	ext := strings.ToLower(path.Ext(name))
	kind = kindsByExt[ext]
	if kind == "" {
		kind = KindOther
	}
	return kind, mime.TypeByExtension(ext)
}
