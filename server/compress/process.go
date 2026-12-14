package compress

import (
	"bytes"
	"image"
	"image/png"
	"math"

	"github.com/disintegration/imaging"
	"github.com/gen2brain/heic"
)

// Process decodes the image with the given extension, applies EXIF
// orientation (imaging.AutoOrientation for JPEG/PNG; the HEIC decoder
// already applies orientation), optionally scales the image down to
// MaxEdge, and re-encodes it.
//
// The output format is PNG for PNG input, JPEG for everything else
// (including HEIC/HEIF, which are converted to JPEG).
//
// It returns ok=false if the file cannot be decoded, is not an image,
// or if the re-encoded result would not be smaller than the input.
// imageHasAlpha reports whether the image contains any transparent
// pixel. It type-switches on the concrete types returned by the
// decoders; unknown types are conservatively treated as opaque.
func imageHasAlpha(img image.Image) bool {
	switch v := img.(type) {
	case *image.NRGBA:
		return !v.Opaque()
	case *image.NRGBA64:
		return !v.Opaque()
	default:
		return false
	}
}

func Process(data []byte, ext string, cfg Config) (out []byte, outExt string, ok bool) {
	if !SupportedExtension(ext) {
		return nil, "", false
	}

	var img image.Image
	var err error
	if ext == "heic" || ext == "heif" {
		// heic.Decode applies EXIF orientation already.
		img, err = heic.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", false
		}
	} else {
		// AutoOrientation(true) makes Decode apply the EXIF
		// orientation to the pixels.
		img, err = imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
		if err != nil {
			return nil, "", false
		}
	}

	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil, "", false
	}

	// Scale down if the image is larger than MaxEdge.
	if cfg.MaxEdgeLength > 0 {
		m := b.Dx()
		if b.Dy() > m {
			m = b.Dy()
		}
		if m > cfg.MaxEdgeLength {
			scale := float64(cfg.MaxEdgeLength) / float64(m)
			nw := int(math.Max(1, math.Round(float64(b.Dx())*scale)))
			nh := int(math.Max(1, math.Round(float64(b.Dy())*scale)))
			img = imaging.Resize(img, nw, nh, imaging.Lanczos)
		}
	}

	var buf bytes.Buffer
	// A PNG without transparency can be stored more compactly as
	// JPEG when ConvertOpaquePNGToJPEG is enabled.
	useJPEG := ext != "png"
	if ext == "png" && cfg.ConvertOpaquePNGToJPEG && !imageHasAlpha(img) {
		useJPEG = true
	}
	if useJPEG {
		q := cfg.JpegQuality
		if q < 1 {
			q = 1
		}
		if q > 100 {
			q = 100
		}
		if err := imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(q)); err != nil {
			return nil, "", false
		}
	} else {
		if err := imaging.Encode(&buf, img, imaging.PNG, imaging.PNGCompressionLevel(png.BestCompression)); err != nil {
			return nil, "", false
		}
	}

	if buf.Len() >= len(data) {
		// Never make the file bigger: keep the original.
		return nil, "", false
	}

	if useJPEG {
		return buf.Bytes(), "jpg", true
	}
	return buf.Bytes(), "png", true
}
