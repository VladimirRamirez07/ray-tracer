// Package render traces rays through a scene and produces an image. It supports
// multi-sample antialiasing and recursive material shading, delegating surface
// scattering to each hit's material, with gamma correction applied when
// resolving the accumulated color of each pixel.
//
// Rendering is parallelized across CPU cores: each image row is rendered by a
// worker goroutine with its own random source seeded from the row index, so the
// output is identical regardless of how many workers run.
package render

import (
	"math"
	"math/rand"
	"runtime"
	"sync"

	"github.com/VladimirRamirez07/ray-tracer/internal/camera"
	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/ppm"
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

var (
	skyTop     = vec.New(0.5, 0.7, 1.0) // light blue, toward the top
	skyHorizon = vec.New(1.0, 1.0, 1.0) // white, toward the horizon
)

// Sky returns the background color for a ray: a vertical gradient from white at
// the horizon to light blue overhead.
func Sky(r ray.Ray) vec.Vec3 {
	unit := r.Direction.Unit()
	t := 0.5 * (unit.Y + 1.0)
	return skyHorizon.Scale(1 - t).Add(skyTop.Scale(t))
}

// rayColor returns the color seen along a ray. On a surface hit it asks the
// surface's material to scatter a new ray and recurses, attenuating by the
// material's color; an absorbed ray contributes black, as does a ray that
// exhausts the depth budget. Rays that escape return the background sky. tMin is
// 0.001 to avoid shadow acne from self-intersection.
func rayColor(r ray.Ray, world hit.Hittable, depth int, rng *rand.Rand) vec.Vec3 {
	if depth <= 0 {
		return vec.New(0, 0, 0)
	}
	if rec, ok := world.Hit(r, 0.001, math.Inf(1)); ok {
		if attenuation, scattered, ok := rec.Mat.Scatter(r, rec, rng); ok {
			return attenuation.Mul(rayColor(scattered, world, depth-1, rng))
		}
		return vec.New(0, 0, 0) // the ray was absorbed
	}
	return Sky(r)
}

// ResolveColor averages an accumulated color over the number of samples, applies
// gamma-2 correction, and converts to an 8-bit RGB color with clamping.
func ResolveColor(sum vec.Vec3, samples int) ppm.Color {
	scale := 1.0 / float64(samples)
	return ppm.Color{
		R: toByte(math.Sqrt(sum.X * scale)),
		G: toByte(math.Sqrt(sum.Y * scale)),
		B: toByte(math.Sqrt(sum.Z * scale)),
	}
}

func toByte(v float64) uint8 {
	switch {
	case v < 0:
		v = 0
	case v > 1:
		v = 1
	}
	return uint8(255.999 * v)
}

// Render renders the world as seen by cam at the given resolution, averaging
// samplesPerPixel jittered samples per pixel and limiting ray recursion to
// maxDepth bounces. It uses one worker goroutine per CPU core.
func Render(cam camera.Camera, width, height, samplesPerPixel, maxDepth int, world hit.Hittable) *ppm.Image {
	return renderWithWorkers(runtime.NumCPU(), cam, width, height, samplesPerPixel, maxDepth, world)
}

// renderWithWorkers renders using exactly numWorkers goroutines. Each row is
// handled by a single worker with a per-row random source, which keeps the
// output deterministic and independent of the worker count. A numWorkers <= 0
// is treated as 1.
func renderWithWorkers(numWorkers int, cam camera.Camera, width, height, samplesPerPixel, maxDepth int, world hit.Hittable) *ppm.Image {
	if numWorkers < 1 {
		numWorkers = 1
	}
	img := ppm.New(width, height)

	rows := make(chan int, height)
	for y := 0; y < height; y++ {
		rows <- y
	}
	close(rows)

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				// Seed per row so output does not depend on scheduling order.
				rng := rand.New(rand.NewSource(int64(y) + 1))
				renderRow(img, cam, y, width, height, samplesPerPixel, maxDepth, world, rng)
			}
		}()
	}
	wg.Wait()

	return img
}

// renderRow renders a single image row. Distinct rows write disjoint pixels, so
// different rows can be rendered concurrently without synchronization.
func renderRow(img *ppm.Image, cam camera.Camera, y, width, height, samplesPerPixel, maxDepth int, world hit.Hittable, rng *rand.Rand) {
	for x := 0; x < width; x++ {
		sum := vec.New(0, 0, 0)
		for s := 0; s < samplesPerPixel; s++ {
			u := (float64(x) + rng.Float64()) / float64(width-1)
			// Image rows go top-to-bottom; the viewport's +Y points up.
			v := 1.0 - (float64(y)+rng.Float64())/float64(height-1)
			sum = sum.Add(rayColor(cam.Ray(u, v, rng), world, maxDepth, rng))
		}
		img.Set(x, y, ResolveColor(sum, samplesPerPixel))
	}
}
