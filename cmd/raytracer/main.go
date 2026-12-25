// Command raytracer is the entry point of the ray tracer.
//
// It renders a scene of matte, metal and glass spheres through a positionable
// camera with depth of field, and writes the result to an image file. The output
// format follows the file extension: .png (default, opens anywhere) or .ppm.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/VladimirRamirez07/ray-tracer/internal/camera"
	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/material"
	"github.com/VladimirRamirez07/ray-tracer/internal/ppm"
	"github.com/VladimirRamirez07/ray-tracer/internal/render"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

func main() {
	out := flag.String("o", "output.png", "output image file (.png or .ppm)")
	width := flag.Int("width", 256, "image width in pixels")
	height := flag.Int("height", 144, "image height in pixels")
	samples := flag.Int("samples", 100, "samples per pixel (antialiasing)")
	depth := flag.Int("depth", 50, "maximum ray bounce depth")
	fov := flag.Float64("fov", 20, "vertical field of view in degrees")
	aperture := flag.Float64("aperture", 0.1, "lens aperture; larger means more depth-of-field blur")
	open := flag.Bool("open", false, "open the rendered image in the default viewer when done")
	flag.Parse()

	if err := run(*out, *width, *height, *samples, *depth, *fov, *aperture, *open); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(path string, width, height, samples, depth int, fov, aperture float64, open bool) error {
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

	lookFrom := vec.New(3, 3, 2)
	lookAt := vec.New(0, 0, -1)
	cam := camera.New(camera.Config{
		LookFrom:    lookFrom,
		LookAt:      lookAt,
		VUp:         vec.New(0, 1, 0),
		VFOVDegrees: fov,
		Aspect:      float64(width) / float64(height),
		Aperture:    aperture,
		FocusDist:   lookFrom.Sub(lookAt).Length(),
	})

	img := render.Render(cam, width, height, samples, depth, world)

	if err := writeImage(img, path); err != nil {
		return err
	}
	fmt.Printf("wrote %dx%d image (%d spp, depth %d, fov %.0f) to %s\n", width, height, samples, depth, fov, path)

	if open {
		if err := openInViewer(path); err != nil {
			// Not fatal: the file was written, we just could not open it.
			fmt.Fprintln(os.Stderr, "note: could not open the image automatically:", err)
		}
	}
	return nil
}

// writeImage writes the image to path, choosing the encoder from the extension:
// .png (default) or .ppm.
func writeImage(img *ppm.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	defer f.Close()

	switch strings.ToLower(filepath.Ext(path)) {
	case ".ppm":
		if err := img.WritePPM(f); err != nil {
			return fmt.Errorf("write ppm: %w", err)
		}
	case ".png", "":
		if err := img.WritePNG(f); err != nil {
			return fmt.Errorf("write png: %w", err)
		}
	default:
		return fmt.Errorf("unsupported output extension %q: use .png or .ppm", filepath.Ext(path))
	}
	return nil
}

// openInViewer opens the file in the operating system's default application.
func openInViewer(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	switch runtime.GOOS {
	case "windows":
		return exec.Command("cmd", "/c", "start", "", abs).Start()
	case "darwin":
		return exec.Command("open", abs).Start()
	default:
		return exec.Command("xdg-open", abs).Start()
	}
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
	world.Add(hit.Sphere{Center: vec.New(-1, 0, -1), Radius: 0.5, Mat: glass})
	world.Add(hit.Sphere{Center: vec.New(-1, 0, -1), Radius: -0.45, Mat: glass})
	world.Add(hit.Sphere{Center: vec.New(1, 0, -1), Radius: 0.5, Mat: metal})

	return world
}
