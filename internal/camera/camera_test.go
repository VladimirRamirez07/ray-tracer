package camera

import (
	"math"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func TestRayThroughCenter(t *testing.T) {
	c := New(16.0 / 9.0)
	r := c.Ray(0.5, 0.5)
	if r.Origin != (vec.New(0, 0, 0)) {
		t.Errorf("origin = %+v, want (0,0,0)", r.Origin)
	}
	// Center of the viewport looks straight down -Z.
	d := r.Direction
	if math.Abs(d.X) > eps || math.Abs(d.Y) > eps || math.Abs(d.Z+1) > eps {
		t.Errorf("center direction = %+v, want (0,0,-1)", d)
	}
}

func TestRayCornersDiffer(t *testing.T) {
	c := New(1.0)
	ll := c.Ray(0, 0).Direction
	ur := c.Ray(1, 1).Direction
	if ll.X >= ur.X || ll.Y >= ur.Y {
		t.Errorf("expected lower-left %+v to have smaller X and Y than upper-right %+v", ll, ur)
	}
}
