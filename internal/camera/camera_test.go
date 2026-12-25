package camera

import (
	"math"
	"math/rand"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func vecAlmost(a, b vec.Vec3) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps && math.Abs(a.Z-b.Z) <= eps
}

func basicCamera(aperture float64) Camera {
	return New(Config{
		LookFrom:    vec.New(0, 0, 0),
		LookAt:      vec.New(0, 0, -1),
		VUp:         vec.New(0, 1, 0),
		VFOVDegrees: 90,
		Aspect:      1,
		Aperture:    aperture,
		FocusDist:   1,
	})
}

func TestRayThroughCenterLooksForward(t *testing.T) {
	c := basicCamera(0)
	r := c.Ray(0.5, 0.5, rand.New(rand.NewSource(1)))
	if r.Origin != (vec.New(0, 0, 0)) {
		t.Errorf("origin = %+v, want (0,0,0)", r.Origin)
	}
	if !vecAlmost(r.Direction, vec.New(0, 0, -1)) {
		t.Errorf("center direction = %+v, want (0,0,-1)", r.Direction)
	}
}

func TestPinholeOriginFixed(t *testing.T) {
	c := basicCamera(0) // aperture 0 -> no lens offset, whatever the rng
	rng := rand.New(rand.NewSource(99))
	for i := 0; i < 100; i++ {
		if got := c.Ray(rng.Float64(), rng.Float64(), rng).Origin; got != (vec.New(0, 0, 0)) {
			t.Fatalf("pinhole origin moved: %+v", got)
		}
	}
}

func TestLookFromDirection(t *testing.T) {
	c := New(Config{
		LookFrom:    vec.New(2, 0, 0),
		LookAt:      vec.New(0, 0, 0),
		VUp:         vec.New(0, 1, 0),
		VFOVDegrees: 90,
		Aspect:      1,
		Aperture:    0,
		FocusDist:   1,
	})
	// Center ray points from the eye toward the target: the -X direction.
	d := c.Ray(0.5, 0.5, rand.New(rand.NewSource(1))).Direction.Unit()
	if !vecAlmost(d, vec.New(-1, 0, 0)) {
		t.Errorf("center direction = %+v, want (-1,0,0)", d)
	}
}
