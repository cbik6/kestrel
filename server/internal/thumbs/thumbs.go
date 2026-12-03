// Package thumbs creates and caches JPEG thumbnails for images, videos, PDFs
// and Office/ODF documents that carry a saved preview.
//
// Thumbnails are keyed by path, size and modification time, so a changed
// file gets a new thumbnail automatically and the cache never needs the
// database.
package thumbs

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp" // register the WebP decoder
	"golang.org/x/sync/singleflight"

	"github.com/cbik6/kestrel/server/internal/library"
)

// Size is a thumbnail size preset.
type Size string

const (
	Small Size = "sm" // grid tiles and ML input
	Large Size = "lg" // the full-screen viewer
)

// ParseSize parses a size query value; "" means Small.
func ParseSize(s string) (Size, bool) {
	switch Size(s) {
	case "", Small:
		return Small, true
	case Large:
		return Large, true
	}
	return "", false
}

func (s Size) pixels() int {
	if s == Large {
		return 1600
	}
	return 360
}

// ErrUnsupported means Kestrel can't make a thumbnail for the file.
var ErrUnsupported = errors.New("thumbnail not supported for this file")

// background fills transparent areas of images, matching the UI's tile
// color; paper does the same for document pages.
var (
	background = color.NRGBA{R: 0x1e, G: 0x20, B: 0x24, A: 0xff}
	paper      = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// Limits for previews stored inside Office files, which are untrusted.
const (
	maxPreviewBytes  = 16 << 20
	maxPreviewPixels = 40_000_000
)

// Service generates thumbnails, at most `concurrency` at a time.
type Service struct {
	lib    *library.Library
	dir    string
	sem    chan struct{}
	group    singleflight.Group
	ffmpeg   string
	pdftoppm string
}

// New creates a Service that stores thumbnails under dir.
func New(lib *library.Library, dir string, concurrency int) (*Service, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	ffmpeg, _ := exec.LookPath("ffmpeg")
	pdftoppm, _ := exec.LookPath("pdftoppm")
	return &Service{
		lib:      lib,
		dir:      dir,
		sem:      make(chan struct{}, max(1, concurrency)),
		ffmpeg:   ffmpeg,
		pdftoppm: pdftoppm,
	}, nil
}

// Get returns the path of the cached thumbnail for rel, creating it first if
// needed. Concurrent requests for the same thumbnail share one render.
func (s *Service) Get(ctx context.Context, rel string, info fs.FileInfo, size Size) (string, error) {
	src := library.ThumbSource(rel)
	if info.IsDir() || src == library.ThumbNone {
		return "", ErrUnsupported
	}
	key := cacheKey(rel, info, size)
	dst := filepath.Join(s.dir, string(size), key[:2], key+".jpg")
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}

	_, err, _ := s.group.Do(dst, func() (any, error) {
		if _, err := os.Stat(dst); err == nil {
			return nil, nil
		}
		select {
		case s.sem <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		defer func() { <-s.sem }()

		data, err := s.render(ctx, rel, src, size.pixels())
		if err != nil {
			return nil, err
		}
		return nil, writeAtomic(dst, data)
	})
	if err != nil {
		return "", err
	}
	return dst, nil
}

func (s *Service) render(ctx context.Context, rel, src string, px int) ([]byte, error) {
	switch src {
	case library.ThumbPDF:
		return s.renderPDF(ctx, rel, px)
	case library.ThumbPackage:
		return s.renderPackage(rel, px)
	case library.ThumbImage:
		data, err := s.renderImage(rel, px)
		if err == nil || s.ffmpeg == "" {
			return data, err
		}
		// Go can't decode some formats (HEIC, AVIF); let ffmpeg try.
	}
	if s.ffmpeg == "" {
		return nil, ErrUnsupported
	}
	return s.renderFFmpeg(ctx, rel, src == library.ThumbVideo, px)
}

func (s *Service) renderImage(rel string, px int) ([]byte, error) {
	f, err := s.lib.Root().Open(library.OSName(rel))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := imaging.Decode(f, imaging.AutoOrientation(true))
	if err != nil {
		return nil, err
	}
	return encode(img, px, background)
}

// renderPDF renders the first page with pdftoppm (poppler-utils), scaled so
// its longer side is px.
func (s *Service) renderPDF(ctx context.Context, rel string, px int) ([]byte, error) {
	if s.pdftoppm == "" {
		return nil, ErrUnsupported
	}
	tmp, err := os.MkdirTemp(s.dir, ".pdf-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out := filepath.Join(tmp, "page")
	cmd := exec.CommandContext(runCtx, s.pdftoppm,
		"-f", "1", "-l", "1", "-singlefile",
		"-scale-to", strconv.Itoa(px),
		"-jpeg", "-jpegopt", "quality=82",
		s.lib.Abs(rel), out,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftoppm (err=%v): %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	return os.ReadFile(out + ".jpg")
}

// packagePreviews are where Office (OOXML) and OpenDocument files keep the
// preview image the saving app may have stored. PowerPoint and LibreOffice
// save one by default; Word and Excel only when asked to.
var packagePreviews = []string{
	"docProps/thumbnail.jpeg",
	"docProps/thumbnail.jpg",
	"docProps/thumbnail.png",
	"Thumbnails/thumbnail.png",
}

// renderPackage uses the preview image stored inside an Office or ODF file.
func (s *Service) renderPackage(rel string, px int) ([]byte, error) {
	f, err := s.lib.Root().Open(library.OSName(rel))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(f, info.Size())
	if err != nil {
		return nil, ErrUnsupported // not a zip: an old binary format renamed, or damaged
	}
	for _, zf := range zr.File {
		if !isPackagePreview(zf.Name) {
			continue
		}
		if zf.UncompressedSize64 > maxPreviewBytes {
			return nil, ErrUnsupported
		}
		rc, err := zf.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxPreviewBytes))
		rc.Close()
		if err != nil {
			return nil, err
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width*cfg.Height > maxPreviewPixels {
			return nil, ErrUnsupported
		}
		img, err := imaging.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrUnsupported
		}
		return encode(img, px, paper)
	}
	return nil, ErrUnsupported
}

func isPackagePreview(name string) bool {
	for _, p := range packagePreviews {
		if name == p {
			return true
		}
	}
	return false
}

func encode(img image.Image, px int, bg color.NRGBA) ([]byte, error) {
	b := img.Bounds()
	if b.Dx() > px || b.Dy() > px {
		img = imaging.Fit(img, px, px, imaging.CatmullRom)
	}
	// JPEG has no alpha channel, so flatten onto the tile color.
	b = img.Bounds()
	flat := imaging.New(b.Dx(), b.Dy(), bg)
	flat = imaging.Overlay(flat, img, image.Pt(0, 0), 1.0)

	var buf bytes.Buffer
	if err := imaging.Encode(&buf, flat, imaging.JPEG, imaging.JPEGQuality(82)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Service) renderFFmpeg(ctx context.Context, rel string, video bool, px int) ([]byte, error) {
	src := s.lib.Abs(rel)
	scale := fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease", px, px)
	// For videos, try a frame one second in (skips black intros), then the
	// first frame for clips shorter than that.
	seeks := []string{"0"}
	if video {
		seeks = []string{"1", "0"}
	}

	var lastErr error
	for _, ss := range seeks {
		runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		cmd := exec.CommandContext(runCtx, s.ffmpeg,
			"-hide_banner", "-loglevel", "error",
			"-ss", ss, "-i", src,
			"-frames:v", "1", "-vf", scale,
			"-f", "image2pipe", "-c:v", "mjpeg", "-q:v", "4", "pipe:1",
		)
		var out, stderr bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		err := cmd.Run()
		cancel()
		if err == nil && out.Len() > 0 {
			return out.Bytes(), nil
		}
		lastErr = fmt.Errorf("ffmpeg (err=%v): %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	return nil, lastErr
}

func cacheKey(rel string, info fs.FileInfo, size Size) string {
	h := sha256.New()
	for _, part := range []string{
		rel,
		strconv.FormatInt(info.Size(), 10),
		strconv.FormatInt(info.ModTime().UnixNano(), 10),
		string(size),
	} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func writeAtomic(dst string, data []byte) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), dst)
}
