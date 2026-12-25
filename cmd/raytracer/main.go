// Command raytracer is the entry point of the ray tracer.
//
// Phase 5 renders a scene combining matte, metal and glass spheres with
// antialiasing and gamma correction, writing the result to a PPM image.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/material"
	"github.com/VladimirRamirez07/ray-tracer/internal/render"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

func main() {
	out := flag.String("o", "output.ppm", "path to the output PPM file")
	width := flag.Int("width", 256, "image width in pixels")
	height := flag.Int("height", 144, "image height in pixels")
	samples := flag.Int("samples", 100, "samples per pixel (antialiasing)")
	depth := flag.Int("depth", 50, "maximum ray bounce depth")
	flag.Parse()

	if err := run(*out, *width, *height, *samples, *depth); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %dx%d image (%d spp, depth %d) to %s\n", *width, *height, *samples, *depth, *out)
}

func run(path string, width, height, samples, depth int) error {
	if width < 1 || height < 1 {
		return fmt.Errorf("invalid dimensions %dx%d: width and height must be >= 1", width, height)
	}
	if samples < 1 {
		return fmt.Errorf("invalid samples %d: must be >= 1", samples)
	}
	if depth < 1 {
		return fmt.Errorf("invalid depth %d: must be >= 1", depth)
	}

	world := scene()

	img := render.Render(width, height, samples, depth, world)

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

// scene builds the classic four-sphere showcase: a matte ground, a matte center
// sphere, a hollow glass sphere on the left and a polished metal sphere on the right.
func scene() *hit.List {
	world := &hit.List{}

	ground := material.Lambertian{Albedo: vec.New(0.8, 0.8, 0.0)}
	center := material.Lambertian{Albedo: vec.New(0.1, 0.2, 0.5)}
	glass := material.Dielectric{RefIdx: 1.5}
	metal := material.NewMetal(vec.New(0.8, 0.6, 0.2), 0.0)

	world.Add(hit.Sphere{Center: vec.New(0, -100.5, -1), Radius: 100, Mat: ground})
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5, Mat: center})
	// Hollow glass: an outer sphere and an inner sphere with a negative radius.
	world.Add(hit.Sphere{Center: vec.New(-1, 0, -1), Radius: 0.5, Mat: glass})
	world.Add(hit.Sphere{Center: vec.New(-1, 0, -1), Radius: -0.45, Mat: glass})
	world.Add(hit.Sphere{Center: vec.New(1, 0, -1), Radius: 0.5, Mat: metal})

	return world
}
