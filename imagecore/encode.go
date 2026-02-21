package imagecore

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"github.com/gen2brain/webp"
)

func Encode(img image.Image, format Format, quality int) ([]byte, error) {
	buf := new(bytes.Buffer)

	switch format {

	case FormatJPEG:
		if quality == 0 {
			quality = 85
		}
		err := jpeg.Encode(buf, img, &jpeg.Options{Quality: quality})
		return buf.Bytes(), err

	case FormatPNG:
		err := png.Encode(buf, img)
		return buf.Bytes(), err

	case FormatWEBP:
		if quality == 0 {
			quality = 85
		}
		err := webp.Encode(buf, img, webp.Options{Quality: quality})
		return buf.Bytes(), err

	default:
		return nil, errors.New("unsupported output format")
	}
}