// Package thumbs creates and caches JPEG thumbnails for images, videos, PDFs
// and Office/ODF documents that carry a saved preview.
//
// Thumbnails are keyed by the file's identity (device and inode), size and
// modification time, so a changed file gets a new thumbnail automatically, a
// renamed or moved one keeps its thumbnail, and the cache never needs the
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

// paper fills the transparent areas of images and document pages.
var paper = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

// Limits for previews stored inside Office files, which are untrusted.
const (
	maxPreviewBytes  = 16 << 20
	maxPreviewPixels = 40_000_000
)

// maxImagePixels is the largest image decoded in Go. A decoded image takes
// about 4 bytes per pixel, so anything larger could use up the memory.
const maxImagePixels = 100_000_000

// renderTimeout bounds one render, including the wait for a free slot.
const renderTimeout = 2 * time.Minute

// Service generates thumbnails, at most `concurrency` at a time for requests
// and one fewer for background jobs.
type Service struct {
	lib *library.Library
	dir string
	// Requests and background jobs have separate limits, so a busy job
	// queue never holds up a thumbnail someone is waiting for.
	sem      chan struct{}
	jobSem   chan struct{}
	group    singleflight.Group
	ffmpeg   string
	pdftoppm string
}

// New creates a Service that stores thumbnails under dir.
func New(lib *library.Library, dir string, concurrency int) (*Service, error) {
	// Check every folder New creates, so a cache that belongs to another
	// user (a changed PUID) fails here, not on every thumbnail later.
	for _, d := range []string{dir, filepath.Join(dir, string(Small)), filepath.Join(dir, string(Large))} {
		if err := mkdirShared(d); err != nil {
			return nil, err
		}
		probe, err := os.CreateTemp(d, ".probe-*")
		if err != nil {
			return nil, fmt.Errorf("%s is not writable by user %d (was it created with a different PUID? "+
				"change its owner or delete the cache volume): %w", d, os.Getuid(), err)
		}
		probe.Close()
		os.Remove(probe.Name())
	}
	ffmpeg, _ := exec.LookPath("ffmpeg")
	pdftoppm, _ := exec.LookPath("pdftoppm")
	concurrency = max(1, concurrency)
	return &Service{
		lib:      lib,
		dir:      dir,
		sem:      make(chan struct{}, concurrency),
		jobSem:   make(chan struct{}, max(1, concurrency-1)),
		ffmpeg:   ffmpeg,
		pdftoppm: pdftoppm,
	}, nil
}

// mkdirShared creates dir, world-writable so the cache keeps working when
// the server later runs as a different user (PUID). The explicit chmod is
// needed because the umask applies to Mkdir; it fails harmlessly on a
// folder that another user created.
func mkdirShared(dir string) error {
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o777)
	return nil
}

// Get returns the path of the cached thumbnail for rel, creating it first if
// needed. Concurrent requests for the same thumbnail share one render.
func (s *Service) Get(ctx context.Context, rel string, info fs.FileInfo, size Size) (string, error) {
	return s.get(ctx, rel, info, size, s.sem)
}

// GetForJob is Get for background jobs, which have their own, lower limit.
func (s *Service) GetForJob(ctx context.Context, rel string, info fs.FileInfo, size Size) (string, error) {
	return s.get(ctx, rel, info, size, s.jobSem)
}

func (s *Service) get(ctx context.Context, rel string, info fs.FileInfo, size Size, sem chan struct{}) (string, error) {
	src := library.ThumbSource(rel)
	if info.IsDir() || src == library.ThumbNone {
		return "", ErrUnsupported
	}
	key := cacheKey(rel, info, size)
	dst := filepath.Join(s.dir, string(size), key[:2], key+".jpg")
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}

	// The render is shared, so it must not stop when the first caller goes
	// away: it runs under its own deadline, and each caller waits only as
	// long as its own context allows.
	done := s.group.DoChan(dst, func() (any, error) {
		if _, err := os.Stat(dst); err == nil {
			return nil, nil
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), renderTimeout)
		defer cancel()
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		defer func() { <-sem }()

		data, err := s.render(ctx, rel, src, size.pixels())
		if err != nil {
			return nil, err
		}
		return nil, writeAtomic(dst, data)
	})
	select {
	case res := <-done:
		if res.Err != nil {
			return "", res.Err
		}
		return dst, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *Service) render(ctx context.Context, rel, src string, px int) ([]byte, error) {
	switch src {
	case library.ThumbPDF:
		return s.renderPDF(ctx, rel, px)
	case library.ThumbPackage:
		return s.renderPackage(rel, px)
	case library.ThumbImage:
		data, err := s.renderImage(rel, px)
		if err == nil || s.ffmpeg == "" || errors.Is(err, ErrUnsupported) {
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
	// Check the size in the header before decoding the whole image.
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, err
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		return nil, ErrUnsupported
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, err := imaging.Decode(f, imaging.AutoOrientation(true))
	if err != nil {
		return nil, err
	}
	return encode(img, px)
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
		if err != nil || int64(cfg.Width)*int64(cfg.Height) > maxPreviewPixels {
			return nil, ErrUnsupported
		}
		img, err := imaging.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ErrUnsupported
		}
		return encode(img, px)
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

func encode(img image.Image, px int) ([]byte, error) {
	b := img.Bounds()
	if b.Dx() > px || b.Dy() > px {
		img = imaging.Fit(img, px, px, imaging.CatmullRom)
	}
	// JPEG has no alpha channel, so flatten onto white.
	b = img.Bounds()
	flat := imaging.New(b.Dx(), b.Dy(), paper)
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
		fileID(rel, info),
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
	if err := mkdirShared(dir); err != nil {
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
	// CreateTemp makes the file private; see mkdirShared.
	if err := tmp.Chmod(0o644); err != nil {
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
