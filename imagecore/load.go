package imagecore

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"

	"github.com/jdeng/goheif"
	"golang.org/x/image/webp"
)

type Format string

const (
	FormatJPEG Format = "jpeg"
	FormatPNG  Format = "png"
	FormatWEBP Format = "webp"
	FormatHEIC Format = "heic"
)

// LoadImage detects format and decodes into image.Image
func LoadImage(data []byte) (image.Image, Format, error) {
	if len(data) < 12 {
		return nil, "", errors.New("file too small")
	}

	// HEIC detection (ftypheic)
	if bytes.Contains(data[:12], []byte("ftypheic")) ||
		bytes.Contains(data[:12], []byte("ftypheix")) ||
		bytes.Contains(data[:12], []byte("ftyphevc")) {

		img, err := goheif.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", err
		}
		return img, FormatHEIC, nil
	}

	// Try JPEG
	if img, err := jpeg.Decode(bytes.NewReader(data)); err == nil {
		return img, FormatJPEG, nil
	}

	// Try PNG
	if img, err := png.Decode(bytes.NewReader(data)); err == nil {
		return img, FormatPNG, nil
	}

	// Try WEBP
	if img, err := webp.Decode(bytes.NewReader(data)); err == nil {
		return img, FormatWEBP, nil
	}

	return nil, "", errors.New("unsupported image format")
}