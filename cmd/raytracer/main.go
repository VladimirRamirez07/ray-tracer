// Command raytracer is the entry point of the ray tracer.
//
// Phase 3 renders a small scene (a sphere resting on a large ground sphere)
// shaded by surface normals, with the sky as the background, and writes the
// result to a PPM image.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/render"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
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

	world := &hit.List{}
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5})      // center sphere
	world.Add(hit.Sphere{Center: vec.New(0, -100.5, -1), Radius: 100}) // ground

	img := render.Render(width, height, world)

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
