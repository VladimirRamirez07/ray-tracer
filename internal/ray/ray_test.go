package ray

import (
	"math"
	"testing"

	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

const eps = 1e-9

func vecAlmost(a, b vec.Vec3) bool {
	return math.Abs(a.X-b.X) <= eps &&
		math.Abs(a.Y-b.Y) <= eps &&
		math.Abs(a.Z-b.Z) <= eps
}

func TestAt(t *testing.T) {
	r := New(vec.New(0, 0, 0), vec.New(1, 2, 3))

	tests := []struct {
		t    float64
		want vec.Vec3
	}{
		{0, vec.New(0, 0, 0)},
		{1, vec.New(1, 2, 3)},
		{2, vec.New(2, 4, 6)},
		{-1, vec.New(-1, -2, -3)},
	}
	for _, tc := range tests {
		if got := r.At(tc.t); !vecAlmost(got, tc.want) {
			t.Errorf("At(%v) = %+v, want %+v", tc.t, got, tc.want)
		}
	}
}

func TestAtWithOffsetOrigin(t *testing.T) {
	r := New(vec.New(1, 1, 1), vec.New(2, 0, 0))
	if got, want := r.At(3), vec.New(7, 1, 1); !vecAlmost(got, want) {
		t.Errorf("At(3) = %+v, want %+v", got, want)
	}
}
