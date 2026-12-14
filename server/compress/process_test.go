package compress

import (
	"bytes"
	"image"
	"image/png"
	"math/rand"
	"testing"

	"github.com/disintegration/imaging"
)

func noisyImage(t *testing.T, w, h int) *image.NRGBA {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	rnd := rand.New(rand.NewSource(42))
	for i := range img.Pix {
		img.Pix[i] = byte(rnd.Intn(256))
	}
	return img
}

func TestSupportedExtension(t *testing.T) {
	for _, ext := range []string{"jpg", "jpeg", "png", "heic", "heif"} {
		if !SupportedExtension(ext) {
			t.Errorf("expected %q to be supported", ext)
		}
	}
	for _, ext := range []string{"gif", "webp", "txt", ""} {
		if SupportedExtension(ext) {
			t.Errorf("expected %q to be unsupported", ext)
		}
	}
}

func TestProcessPNGReducesSize(t *testing.T) {
	img := noisyImage(t, 3000, 2000)
	var src bytes.Buffer
	if err := png.Encode(&src, img); err != nil {
		t.Fatal(err)
	}
	data := src.Bytes()

	cfg := Config{EnableImageCompression: true, MinSizeToProcessKB: 0, MaxEdgeLength: 2560, JpegQuality: 85}
	out, outExt, ok := Process(data, "png", cfg)
	if !ok {
		t.Fatal("expected PNG to be processed")
	}
	if outExt != "png" {
		t.Errorf("expected output extension png, got %q", outExt)
	}
	if len(out) >= len(data) {
		t.Errorf("expected smaller output: in=%d out=%d", len(data), len(out))
	}
}

func TestProcessJPEGReducesSize(t *testing.T) {
	img := noisyImage(t, 2000, 1500)
	var src bytes.Buffer
	if err := imaging.Encode(&src, img, imaging.JPEG, imaging.JPEGQuality(100)); err != nil {
		t.Fatal(err)
	}
	data := src.Bytes()

	cfg := Config{EnableImageCompression: true, MinSizeToProcessKB: 0, MaxEdgeLength: 0, JpegQuality: 85}
	out, outExt, ok := Process(data, "jpg", cfg)
	if !ok {
		t.Fatal("expected JPEG to be processed")
	}
	if outExt != "jpg" {
		t.Errorf("expected output extension jpg, got %q", outExt)
	}
	if len(out) >= len(data) {
		t.Errorf("expected smaller output: in=%d out=%d", len(data), len(out))
	}
}

func TestProcessUnsupportedExtension(t *testing.T) {
	data := []byte("fake")
	if _, _, ok := Process(data, "gif", Config{}); ok {
		t.Error("expected unsupported extension to be rejected")
	}
}

func TestProcessInvalidData(t *testing.T) {
	if _, _, ok := Process([]byte("not an image"), "png", Config{}); ok {
		t.Error("expected invalid data to be rejected")
	}
}

func TestProcessOpaquePNGToJPEG(t *testing.T) {
	img := noisyImage(t, 2000, 1500)
	// Make the image opaque (no alpha channel).
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	var src bytes.Buffer
	if err := png.Encode(&src, img); err != nil {
		t.Fatal(err)
	}
	data := src.Bytes()

	cfg := Config{EnableImageCompression: true, MinSizeToProcessKB: 0, MaxEdgeLength: 0, JpegQuality: 85, ConvertOpaquePNGToJPEG: true}
	out, outExt, ok := Process(data, "png", cfg)
	if !ok {
		t.Fatal("expected opaque PNG to be converted to JPEG")
	}
	if outExt != "jpg" {
		t.Errorf("expected output extension jpg, got %q", outExt)
	}
	if !hasJPEGHeader(out) {
		t.Error("expected JPEG output")
	}
}

func hasJPEGHeader(b []byte) bool {
	return len(b) > 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF
}
