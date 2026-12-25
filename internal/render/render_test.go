package render

import (
	"math"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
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

func TestToPPMColor(t *testing.T) {
	tests := []struct {
		in   vec.Vec3
		want [3]uint8
	}{
		{vec.New(0, 0, 0), [3]uint8{0, 0, 0}},
		{vec.New(1, 1, 1), [3]uint8{255, 255, 255}},
		{vec.New(0.5, 0.5, 0.5), [3]uint8{127, 127, 127}},
		{vec.New(-1, 2, 0.5), [3]uint8{0, 255, 127}},
	}
	for _, tc := range tests {
		got := ToPPMColor(tc.in)
		if got.R != tc.want[0] || got.G != tc.want[1] || got.B != tc.want[2] {
			t.Errorf("ToPPMColor(%+v) = %+v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestRayColorHitsSphere(t *testing.T) {
	world := &hit.List{}
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5})
	// Ray straight at the sphere: normal at the hit is (0,0,1) -> color (0.5,0.5,1).
	got := RayColor(ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1)), world)
	want := vec.New(0.5, 0.5, 1.0)
	if math.Abs(got.X-want.X) > eps || math.Abs(got.Y-want.Y) > eps || math.Abs(got.Z-want.Z) > eps {
		t.Errorf("RayColor(hit) = %+v, want %+v", got, want)
	}
}

func TestRayColorMissReturnsSky(t *testing.T) {
	world := &hit.List{}
	world.Add(hit.Sphere{Center: vec.New(0, 0, -1), Radius: 0.5})
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 1, 0)) // points away from the sphere
	got := RayColor(r, world)
	want := Sky(r)
	if got != want {
		t.Errorf("RayColor(miss) = %+v, want Sky = %+v", got, want)
	}
}

func TestRenderDimensionsAndGradient(t *testing.T) {
	w, h := 20, 30
	img := Render(w, h, &hit.List{}) // empty world -> pure sky
	if img.Width != w || img.Height != h {
		t.Fatalf("image is %dx%d, want %dx%d", img.Width, img.Height, w, h)
	}
	top := img.At(w/2, 0)
	bottom := img.At(w/2, h-1)
	if top.R >= bottom.R {
		t.Errorf("expected top red %d < bottom red %d (bluer at top)", top.R, bottom.R)
	}
}
