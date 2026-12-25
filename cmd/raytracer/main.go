// Command raytracer is the entry point of the ray tracer.
//
// Phase 0 renders a simple RGB gradient and writes it to a PPM file. Its only
// purpose is to validate the toolchain, the image buffer, and the output
// pipeline end to end before real rendering begins in later phases.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/VladimirRamirez07/ray-tracer/internal/ppm"
)

func main() {
	out := flag.String("o", "output.ppm", "path to the output PPM file")
	width := flag.Int("width", 256, "image width in pixels")
	height := flag.Int("height", 256, "image height in pixels")
	flag.Parse()

	if err := run(*out, *width, *height); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %dx%d image to %s\n", *width, *height, *out)
}

// run renders the gradient of the given size and writes it to path.
func run(path string, width, height int) error {
	if width < 1 || height < 1 {
		return fmt.Errorf("invalid dimensions %dx%d: width and height must be >= 1", width, height)
	}

	img := ppm.New(width, height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := scale(x, width)
			g := scale(y, height)
			b := 0.25
			img.Set(x, y, ppm.Color{
				R: uint8(255.999 * r),
				G: uint8(255.999 * g),
				B: uint8(255.999 * b),
			})
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	defer f.Close()

	if err := img.WritePPM(f); err != nil {
		return fmt.Errorf("write ppm: %w", err)
	}
	return nil
}

// scale maps an index in [0, size) to a value in [0, 1].
func scale(index, size int) float64 {
	if size == 1 {
		return 0
	}
	return float64(index) / float64(size-1)
}
