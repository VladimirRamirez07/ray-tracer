package material

import (
	"math"
	"math/rand"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func vecAlmost(a, b vec.Vec3) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps && math.Abs(a.Z-b.Z) <= eps
}

func TestReflect(t *testing.T) {
	// A ray going down-right bounces off a floor to up-right.
	got := reflect(vec.New(1, -1, 0), vec.New(0, 1, 0))
	if !vecAlmost(got, vec.New(1, 1, 0)) {
		t.Errorf("reflect = %+v, want (1,1,0)", got)
	}
}

func TestRefractStraightThrough(t *testing.T) {
	// Equal indices (ratio 1): the ray passes straight through.
	got := refract(vec.New(0, -1, 0), vec.New(0, 1, 0), 1.0)
	if !vecAlmost(got, vec.New(0, -1, 0)) {
		t.Errorf("refract = %+v, want (0,-1,0)", got)
	}
}

func TestLambertianScatter(t *testing.T) {
	m := Lambertian{Albedo: vec.New(0.5, 0.4, 0.3)}
	rec := hit.Record{P: vec.New(1, 2, 3), Normal: vec.New(0, 1, 0), FrontFace: true}
	rng := rand.New(rand.NewSource(1))
	att, scattered, ok := m.Scatter(ray.New(vec.New(0, 0, 0), vec.New(0, -1, 0)), rec, rng)
	if !ok {
		t.Fatal("expected scatter, got absorbed")
	}
	if att != m.Albedo {
		t.Errorf("attenuation = %+v, want albedo %+v", att, m.Albedo)
	}
	if scattered.Origin != rec.P {
		t.Errorf("scattered origin = %+v, want %+v", scattered.Origin, rec.P)
	}
}

func TestMetalMirrorReflection(t *testing.T) {
	m := NewMetal(vec.New(1, 1, 1), 0)
	rec := hit.Record{P: vec.New(0, 0, 0), Normal: vec.New(0, 1, 0), FrontFace: true}
	in := ray.New(vec.New(0, 0, 0), vec.New(1, -1, 0))
	rng := rand.New(rand.NewSource(1))
	att, scattered, ok := m.Scatter(in, rec, rng)
	if !ok {
		t.Fatal("expected reflection, got absorbed")
	}
	if att != m.Albedo {
		t.Errorf("attenuation = %+v, want %+v", att, m.Albedo)
	}
	inv := math.Sqrt2 / 2
	if !vecAlmost(scattered.Direction, vec.New(inv, inv, 0)) {
		t.Errorf("reflected direction = %+v, want (%v,%v,0)", scattered.Direction, inv, inv)
	}
}

func TestMetalFuzzClamped(t *testing.T) {
	if m := NewMetal(vec.New(1, 1, 1), 5); m.Fuzz != 1 {
		t.Errorf("fuzz = %v, want clamped to 1", m.Fuzz)
	}
	if m := NewMetal(vec.New(1, 1, 1), -2); m.Fuzz != 0 {
		t.Errorf("fuzz = %v, want clamped to 0", m.Fuzz)
	}
}

func TestDielectricAlwaysScatters(t *testing.T) {
	d := Dielectric{RefIdx: 1.5}
	rec := hit.Record{P: vec.New(0, 0, 0), Normal: vec.New(0, 1, 0), FrontFace: true}
	in := ray.New(vec.New(0, 0, 0), vec.New(0, -1, 0))
	rng := rand.New(rand.NewSource(1))
	att, _, ok := d.Scatter(in, rec, rng)
	if !ok {
		t.Fatal("dielectric should always scatter")
	}
	if att != (vec.New(1, 1, 1)) {
		t.Errorf("attenuation = %+v, want white", att)
	}
}
