// Command raytracer is the entry point of the ray tracer.
//
// Phase 2 renders a background sky gradient by tracing one ray per pixel through
// a simple fixed camera and writing the result to a PPM image. Scene geometry
// arrives in the next phase.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/VladimirRamirez07/ray-tracer/internal/render"
)

func main() {
	out := flag.String("o", "output.ppm", "path to the output PPM file")
	width := flag.Int("width", 256, "image width in pixels")
	height := flag.Int("height", 144, "image height in pixels")
	flag.Parse()

	if err := run(*out, *width, *height); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %dx%d image to %s\n", *width, *height, *out)
}

func run(path string, width, height int) error {
	if width < 1 || height < 1 {
		return fmt.Errorf("invalid dimensions %dx%d: width and height must be >= 1", width, height)
	}

	img := render.RenderSky(width, height)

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
