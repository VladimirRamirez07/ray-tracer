package render

import (
	"math"
	"math/rand"
	"runtime"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/camera"
	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/material"
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func TestSkyEndpoints(t *testing.T) {
	up := Sky(ray.New(vec.New(0, 0, 0), vec.New(0, 1, 0)))
	if math.Abs(up.X-0.5) > eps || math.Abs(up.Y-0.7) > eps || math.Abs(up.Z-1.0) > eps {
		t.Errorf("Sky(up) = %+v, want (0.5, 0.7, 1.0)", up)
	}
	down := Sky(ray.New(vec.New(0, 0, 0), vec.New(0, -1, 0)))
	if math.Abs(down.X-1) > eps || math.Abs(down.Y-1) > eps || math.Abs(down.Z-1) > eps {
		t.Errorf("Sky(down) = %+v, want (1, 1, 1)", down)
	}
}

func TestResolveColorAveragesAndGammaCorrects(t *testing.T) {
	// Four samples summing to (1,1,1) -> average 0.25 -> gamma sqrt(0.25)=0.5.
	got := ResolveColor(vec.New(1, 1, 1), 4)
	const want uint8 = 127 // 255.999 * sqrt(0.25) truncated
	if got.R != want || got.G != want || got.B != want {
		t.Errorf("ResolveColor = %+v, want all %d", got, want)
	}
}

func TestResolveColorClamps(t *testing.T) {
	got := ResolveColor(vec.New(100, 100, 100), 1) // way over 1 after gamma
	if got.R != 255 || got.G != 255 || got.B != 255 {
		t.Errorf("ResolveColor clamp = %+v, want 255s", got)
	}
}

func TestRayColorDepthZeroIsBlack(t *testing.T) {
	world := &hit.List{}
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5})
	rng := rand.New(rand.NewSource(1))
	got := rayColor(ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1)), world, 0, rng)
	if got != (vec.New(0, 0, 0)) {
		t.Errorf("depth 0 color = %+v, want black", got)
	}
}

func TestRayColorMissIsSky(t *testing.T) {
	world := &hit.List{}
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5})
	rng := rand.New(rand.NewSource(1))
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 1, 0)) // away from the sphere
	if got, want := rayColor(r, world, 10, rng), Sky(r); got != want {
		t.Errorf("miss color = %+v, want Sky %+v", got, want)
	}
}

func TestRenderDimensionsAndGradient(t *testing.T) {
	w, h := 20, 30
	cam := camera.New(camera.Config{
		LookFrom:    vec.New(0, 0, 0),
		LookAt:      vec.New(0, 0, -1),
		VUp:         vec.New(0, 1, 0),
		VFOVDegrees: 90,
		Aspect:      float64(w) / float64(h),
		Aperture:    0,
		FocusDist:   1,
	})
	img := Render(cam, w, h, 16, 2, &hit.List{}) // empty world -> pure sky
	if img.Width != w || img.Height != h {
		t.Fatalf("image is %dx%d, want %dx%d", img.Width, img.Height, w, h)
	}
	if top, bottom := img.At(w/2, 0), img.At(w/2, h-1); top.R >= bottom.R {
		t.Errorf("expected top red %d < bottom red %d (bluer at top)", top.R, bottom.R)
	}
}

// benchScene builds a small world and camera for deterministic tests and benchmarks.
func benchScene(w, h int) (camera.Camera, *hit.List) {
	world := &hit.List{}
	world.Add(hit.Sphere{Center: vec.New(0, -100.5, -1), Radius: 100, Mat: material.Lambertian{Albedo: vec.New(0.8, 0.8, 0)}})
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5, Mat: material.Lambertian{Albedo: vec.New(0.1, 0.2, 0.5)}})
	world.Add(hit.Sphere{Center: vec.New(1, 0, -1), Radius: 0.5, Mat: material.NewMetal(vec.New(0.8, 0.6, 0.2), 0)})
	cam := camera.New(camera.Config{
		LookFrom:    vec.New(0, 0, 0),
		LookAt:      vec.New(0, 0, -1),
		VUp:         vec.New(0, 1, 0),
		VFOVDegrees: 90,
		Aspect:      float64(w) / float64(h),
		Aperture:    0,
		FocusDist:   1,
	})
	return cam, world
}

// TestRenderDeterministicAcrossWorkers verifies the parallel render produces the
// exact same image regardless of the number of workers.
func TestRenderDeterministicAcrossWorkers(t *testing.T) {
	w, h := 40, 30
	cam, world := benchScene(w, h)
	serial := renderWithWorkers(1, cam, w, h, 8, 5, world)
	parallel := renderWithWorkers(4, cam, w, h, 8, 5, world)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if serial.At(x, y) != parallel.At(x, y) {
				t.Fatalf("pixel (%d,%d) differs: serial %+v vs parallel %+v",
					x, y, serial.At(x, y), parallel.At(x, y))
			}
		}
	}
}

func BenchmarkRenderSerial(b *testing.B) {
	w, h := 120, 80
	cam, world := benchScene(w, h)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderWithWorkers(1, cam, w, h, 16, 10, world)
	}
}

func BenchmarkRenderParallel(b *testing.B) {
	w, h := 120, 80
	cam, world := benchScene(w, h)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderWithWorkers(runtime.NumCPU(), cam, w, h, 16, 10, world)
	}
}
