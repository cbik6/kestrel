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
	".docm": KindDocument, ".xlsm": KindDocument, ".pptm": KindDocument, ".ppsx": KindDocument,
	".tsv": KindDocument, ".json": KindDocument, ".log": KindDocument, ".epub": KindDocument,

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

// Thumbnail sources: how a file's thumbnail is made, if it can have one.
const (
	ThumbNone    = ""
	ThumbImage   = "image"   // decoded in Go, or by ffmpeg for HEIC/AVIF
	ThumbVideo   = "video"   // a frame from ffmpeg
	ThumbPDF     = "pdf"     // the first page, rendered by pdftoppm
	ThumbPackage = "package" // the preview image saved inside an Office or ODF file
)

var packageExts = map[string]bool{
	".docx": true, ".docm": true, ".xlsx": true, ".xlsm": true,
	".pptx": true, ".pptm": true, ".ppsx": true,
	".odt": true, ".ods": true, ".odp": true,
}

// ThumbSource reports how a thumbnail for the file name would be made, or
// ThumbNone if Kestrel can't make one. It only looks at the extension.
func ThumbSource(name string) string {
	ext := strings.ToLower(path.Ext(name))
	switch {
	case ext == ".pdf":
		return ThumbPDF
	case packageExts[ext]:
		return ThumbPackage
	}
	switch kindsByExt[ext] {
	case KindImage:
		return ThumbImage
	case KindVideo:
		return ThumbVideo
	}
	return ThumbNone
}
