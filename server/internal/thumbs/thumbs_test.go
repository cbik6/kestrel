package thumbs

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/cbik6/kestrel/server/internal/library"
)

func newService(t *testing.T, files map[string][]byte) *Service {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := library.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lib.Close() })
	svc, err := New(lib, t.TempDir(), 2)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func get(t *testing.T, svc *Service, rel string, size Size) (image.Image, error) {
	t.Helper()
	info, err := svc.lib.Root().Stat(rel)
	if err != nil {
		t.Fatal(err)
	}
	p, err := svc.Get(context.Background(), rel, info, size)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatalf("thumbnail for %s is not a JPEG: %v", rel, err)
	}
	return img, nil
}

func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: 200, G: 60, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func zipOf(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImageThumbnail(t *testing.T) {
	svc := newService(t, map[string][]byte{"photo.jpg": jpegOf(t, 800, 400)})
	img, err := get(t, svc, "photo.jpg", Small)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 360 || b.Dy() != 180 {
		t.Errorf("small thumbnail is %dx%d, want 360x180", b.Dx(), b.Dy())
	}
}

func TestOfficePreview(t *testing.T) {
	svc := newService(t, map[string][]byte{
		"deck.pptx": zipOf(t, map[string][]byte{
			"[Content_Types].xml":     []byte("<Types/>"),
			"docProps/thumbnail.jpeg": jpegOf(t, 256, 144),
		}),
		"sheet.ods": zipOf(t, map[string][]byte{
			"mimetype":                 []byte("application/vnd.oasis.opendocument.spreadsheet"),
			"Thumbnails/thumbnail.png": pngOf(t, 181, 256),
		}),
		"plain.docx":   zipOf(t, map[string][]byte{"word/document.xml": []byte("<w:document/>")}),
		"renamed.xlsx": []byte("not a zip file"),
		"notes.txt":    []byte("hello"),
	})

	img, err := get(t, svc, "deck.pptx", Small)
	if err != nil {
		t.Fatalf("pptx preview: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 256 || b.Dy() != 144 {
		t.Errorf("pptx preview is %dx%d, want the stored 256x144", b.Dx(), b.Dy())
	}
	if _, err := get(t, svc, "sheet.ods", Large); err != nil {
		t.Fatalf("ods preview: %v", err)
	}
	for _, name := range []string{"plain.docx", "renamed.xlsx", "notes.txt"} {
		if _, err := get(t, svc, name, Small); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: got %v, want ErrUnsupported", name, err)
		}
	}
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, w, h)) // fully transparent
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPDFThumbnail(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("pdftoppm (poppler-utils) is not installed")
	}
	svc := newService(t, map[string][]byte{"letter.pdf": minimalPDF()})
	img, err := get(t, svc, "letter.pdf", Small)
	if err != nil {
		t.Fatal(err)
	}
	// US Letter is 612x792 points, so the long side is the height.
	if b := img.Bounds(); b.Dy() != 360 || b.Dx() < 270 || b.Dx() > 290 {
		t.Errorf("pdf thumbnail is %dx%d, want about 278x360", b.Dx(), b.Dy())
	}
}

// minimalPDF builds a valid one-page PDF with a correct cross-reference table.
func minimalPDF() []byte {
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>",
		"<< /Length 35 >>\nstream\n0 0 1 rg 72 600 200 100 re f\nendstream",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return buf.Bytes()
}

func TestTransparentImageIsFlattenedOnWhite(t *testing.T) {
	svc := newService(t, map[string][]byte{"logo.png": pngOf(t, 64, 64)})
	img, err := get(t, svc, "logo.png", Small)
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, _ := img.At(32, 32).RGBA(); r>>8 < 250 || g>>8 < 250 || b>>8 < 250 {
		t.Errorf("transparent pixel became #%02x%02x%02x, want white", r>>8, g>>8, b>>8)
	}
}

// hugePNG is the start of a PNG whose header claims w x h pixels. Reading
// the size needs no more of the file.
func hugePNG(w, h uint32) []byte {
	ihdr := []byte("IHDR")
	ihdr = binary.BigEndian.AppendUint32(ihdr, w)
	ihdr = binary.BigEndian.AppendUint32(ihdr, h)
	ihdr = append(ihdr, 8, 2, 0, 0, 0) // 8-bit RGB
	out := []byte("\x89PNG\r\n\x1a\n")
	out = binary.BigEndian.AppendUint32(out, 13)
	out = append(out, ihdr...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(ihdr))
}

func TestHugeImageIsNotDecoded(t *testing.T) {
	svc := newService(t, map[string][]byte{"huge.png": hugePNG(20000, 20000)})
	if _, err := get(t, svc, "huge.png", Small); !errors.Is(err, ErrUnsupported) {
		t.Errorf("400-megapixel image: got %v, want ErrUnsupported", err)
	}
}

func TestRenamedFileKeepsItsThumbnail(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("thumbnails are keyed by path where there are no inodes")
	}
	svc := newService(t, map[string][]byte{"old.jpg": jpegOf(t, 80, 40)})
	root := svc.lib.Root()
	info, err := root.Stat("old.jpg")
	if err != nil {
		t.Fatal(err)
	}
	before, err := svc.Get(context.Background(), "old.jpg", info, Small)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Rename("old.jpg", "new.jpg"); err != nil {
		t.Fatal(err)
	}
	if info, err = root.Stat("new.jpg"); err != nil {
		t.Fatal(err)
	}
	after, err := svc.Get(context.Background(), "new.jpg", info, Small)
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("renamed file got a new thumbnail %s, want the cached %s", after, before)
	}
}

func TestCancelledRequestDoesNotFailTheRender(t *testing.T) {
	svc := newService(t, map[string][]byte{"photo.jpg": jpegOf(t, 80, 40)})
	info, err := svc.lib.Root().Stat("photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	// Hold the only free slots so the first request has to wait.
	for range cap(svc.sem) {
		svc.sem <- struct{}{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() {
		_, err := svc.Get(ctx, "photo.jpg", info, Small)
		first <- err
	}()
	second := make(chan error, 1)
	go func() {
		_, err := svc.Get(context.Background(), "photo.jpg", info, Small)
		second <- err
	}()
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled request: got %v, want context.Canceled", err)
	}
	for range cap(svc.sem) {
		<-svc.sem
	}
	if err := <-second; err != nil {
		t.Errorf("the other request for the same thumbnail failed: %v", err)
	}
}
