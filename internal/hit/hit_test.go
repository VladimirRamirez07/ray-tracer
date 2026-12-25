package hit

import (
	"math"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func vecAlmost(a, b vec.Vec3) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps && math.Abs(a.Z-b.Z) <= eps
}

func TestSphereHitFront(t *testing.T) {
	s := Sphere{Center: vec.New(0, 0, -1), Radius: 0.5}
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1))
	rec, ok := s.Hit(r, 0, math.Inf(1))
	if !ok {
		t.Fatal("expected hit, got miss")
	}
	if math.Abs(rec.T-0.5) > eps {
		t.Errorf("t = %v, want 0.5", rec.T)
	}
	if !vecAlmost(rec.P, vec.New(0, 0, -0.5)) {
		t.Errorf("P = %+v, want (0,0,-0.5)", rec.P)
	}
	if !vecAlmost(rec.Normal, vec.New(0, 0, 1)) {
		t.Errorf("Normal = %+v, want (0,0,1)", rec.Normal)
	}
	if !rec.FrontFace {
		t.Error("expected FrontFace = true")
	}
}

func TestSphereMiss(t *testing.T) {
	s := Sphere{Center: vec.New(0, 0, -1), Radius: 0.5}
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 1, 0))
	if _, ok := s.Hit(r, 0, math.Inf(1)); ok {
		t.Error("expected miss, got hit")
	}
}

func TestSphereRangeExcludesHit(t *testing.T) {
	s := Sphere{Center: vec.New(0, 0, -1), Radius: 0.5}
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1))
	if _, ok := s.Hit(r, 0, 0.1); ok {
		t.Error("expected miss because hit (t=0.5) is outside [0,0.1]")
	}
}

func TestSphereInsideGivesFlippedNormal(t *testing.T) {
	s := Sphere{Center: vec.New(0, 0, 0), Radius: 1}
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1)) // ray starts at the center
	rec, ok := s.Hit(r, 0, math.Inf(1))
	if !ok {
		t.Fatal("expected hit from inside")
	}
	if rec.FrontFace {
		t.Error("expected FrontFace = false when hitting from inside")
	}
	// Outward normal at the hit points to -Z; stored normal must face the ray (+Z).
	if !vecAlmost(rec.Normal, vec.New(0, 0, 1)) {
		t.Errorf("Normal = %+v, want (0,0,1) facing the ray", rec.Normal)
	}
}

func TestListReturnsClosest(t *testing.T) {
	world := &List{}
	world.Add(Sphere{Center: vec.New(0, 0, -3), Radius: 0.5}) // farther
	world.Add(Sphere{Center: vec.New(0, 0, -1), Radius: 0.5}) // nearer
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1))
	rec, ok := world.Hit(r, 0, math.Inf(1))
	if !ok {
		t.Fatal("expected hit")
	}
	if math.Abs(rec.T-0.5) > eps {
		t.Errorf("closest t = %v, want 0.5 (nearer sphere)", rec.T)
	}
}

func TestEmptyListMisses(t *testing.T) {
	world := &List{}
	r := ray.New(vec.New(0, 0, 0), vec.New(0, 0, -1))
	if _, ok := world.Hit(r, 0, math.Inf(1)); ok {
		t.Error("expected miss on empty world")
	}
}
