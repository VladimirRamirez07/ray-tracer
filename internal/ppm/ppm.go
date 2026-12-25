// Package ppm provides a minimal RGB image buffer and a plain-text PPM (P3)
// encoder. It is the output layer for the ray tracer: the renderer fills an
// Image, and WritePPM serializes it to a stream.
package ppm

import (
	"bufio"
	"fmt"
	"io"
)

// Color is an 8-bit-per-channel RGB color.
type Color struct {
	R, G, B uint8
}

// Image is an RGB pixel buffer addressed as (x, y) with the origin at the
// top-left corner.
type Image struct {
	Width  int
	Height int
	pixels []Color
}

// New returns an Image of the given size with every pixel set to black.
func New(width, height int) *Image {
	return &Image{
		Width:  width,
		Height: height,
		pixels: make([]Color, width*height),
	}
}

// Set stores c at pixel (x, y). It panics if the coordinate is out of range.
func (img *Image) Set(x, y int, c Color) {
	img.pixels[img.index(x, y)] = c
}

// At returns the color stored at pixel (x, y). It panics if out of range.
func (img *Image) At(x, y int) Color {
	return img.pixels[img.index(x, y)]
}

func (img *Image) index(x, y int) int {
	if x < 0 || x >= img.Width || y < 0 || y >= img.Height {
		panic(fmt.Sprintf("ppm: pixel (%d,%d) out of bounds for %dx%d image", x, y, img.Width, img.Height))
	}
	return y*img.Width + x
}

// WritePPM encodes the image as a plain-text PPM (P3) stream.
func (img *Image) WritePPM(w io.Writer) error {
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "P3\n%d %d\n255\n", img.Width, img.Height); err != nil {
		return err
	}
	for _, c := range img.pixels {
		if _, err := fmt.Fprintf(bw, "%d %d %d\n", c.R, c.G, c.B); err != nil {
			return err
		}
	}
	return bw.Flush()
}
