package render

import (
	"math"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func TestSkyEndpoints(t *testing.T) {
	// Straight up: t = 1, so the color is the top (blue).
	up := Sky(ray.New(vec.New(0, 0, 0), vec.New(0, 1, 0)))
	if math.Abs(up.X-0.5) > eps || math.Abs(up.Y-0.7) > eps || math.Abs(up.Z-1.0) > eps {
		t.Errorf("Sky(up) = %+v, want (0.5, 0.7, 1.0)", up)
	}
	// Straight down: t = 0, so the color is the horizon (white).
	down := Sky(ray.New(vec.New(0, 0, 0), vec.New(0, -1, 0)))
	if math.Abs(down.X-1) > eps || math.Abs(down.Y-1) > eps || math.Abs(down.Z-1) > eps {
		t.Errorf("Sky(down) = %+v, want (1, 1, 1)", down)
	}
}

func TestSkyMidpoint(t *testing.T) {
	// A horizontal ray has unit.Y = 0, so t = 0.5: halfway between the colors.
	mid := Sky(ray.New(vec.New(0, 0, 0), vec.New(1, 0, 0)))
	want := vec.New(0.75, 0.85, 1.0)
	if math.Abs(mid.X-want.X) > eps || math.Abs(mid.Y-want.Y) > eps || math.Abs(mid.Z-want.Z) > eps {
		t.Errorf("Sky(horizontal) = %+v, want %+v", mid, want)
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
		{vec.New(-1, 2, 0.5), [3]uint8{0, 255, 127}}, // clamped
	}
	for _, tc := range tests {
		got := ToPPMColor(tc.in)
		if got.R != tc.want[0] || got.G != tc.want[1] || got.B != tc.want[2] {
			t.Errorf("ToPPMColor(%+v) = %+v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestRenderSkyDimensionsAndGradient(t *testing.T) {
	w, h := 20, 30
	img := RenderSky(w, h)
	if img.Width != w || img.Height != h {
		t.Fatalf("image is %dx%d, want %dx%d", img.Width, img.Height, w, h)
	}
	// The top of the image is bluer (less red) than the bottom.
	top := img.At(w/2, 0)
	bottom := img.At(w/2, h-1)
	if top.R >= bottom.R {
		t.Errorf("expected top redder-value %d to be less than bottom %d", top.R, bottom.R)
	}
}
