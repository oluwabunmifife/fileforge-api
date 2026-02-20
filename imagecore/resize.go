package imagecore

import (
	"image"

	"github.com/disintegration/imaging"
)

// Resize keeps aspect ratio if width or height = 0
func Resize(img image.Image, width, height int) image.Image {
	return imaging.Resize(img, width, height, imaging.Lanczos)
}