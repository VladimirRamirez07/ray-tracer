package ppm

import (
	"image"
	"image/color"
	"image/png"
	"io"
)

// WritePNG encodes the image as PNG. Unlike PPM, PNG opens natively in most
// image viewers and browsers, so it is the convenient format for viewing a render.
func (img *Image) WritePNG(w io.Writer) error {
	m := image.NewRGBA(image.Rect(0, 0, img.Width, img.Height))
	for y := 0; y < img.Height; y++ {
		for x := 0; x < img.Width; x++ {
			c := img.At(x, y)
			m.SetRGBA(x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: 255})
		}
	}
	return png.Encode(w, m)
}
