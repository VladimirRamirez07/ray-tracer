package vec

import (
	"math"
	"math/rand"
	"testing"
)

const eps = 1e-9

func almost(a, b float64) bool { return math.Abs(a-b) <= eps }

func vecAlmost(a, b Vec3) bool {
	return almost(a.X, b.X) && almost(a.Y, b.Y) && almost(a.Z, b.Z)
}

func TestAddSubNeg(t *testing.T) {
	a := New(1, 2, 3)
	b := New(4, 5, 6)
	if got, want := a.Add(b), New(5, 7, 9); !vecAlmost(got, want) {
		t.Errorf("Add = %+v, want %+v", got, want)
	}
	if got, want := b.Sub(a), New(3, 3, 3); !vecAlmost(got, want) {
		t.Errorf("Sub = %+v, want %+v", got, want)
	}
	if got, want := a.Neg(), New(-1, -2, -3); !vecAlmost(got, want) {
		t.Errorf("Neg = %+v, want %+v", got, want)
	}
}

func TestScaleDivMul(t *testing.T) {
	a := New(1, -2, 4)
	if got, want := a.Scale(2), New(2, -4, 8); !vecAlmost(got, want) {
		t.Errorf("Scale = %+v, want %+v", got, want)
	}
	if got, want := a.Div(2), New(0.5, -1, 2); !vecAlmost(got, want) {
		t.Errorf("Div = %+v, want %+v", got, want)
	}
	if got, want := a.Mul(New(3, 3, 3)), New(3, -6, 12); !vecAlmost(got, want) {
		t.Errorf("Mul = %+v, want %+v", got, want)
	}
}

func TestDot(t *testing.T) {
	if got, want := New(1, 2, 3).Dot(New(4, -5, 6)), 12.0; !almost(got, want) {
		t.Errorf("Dot = %v, want %v", got, want)
	}
	// Perpendicular vectors have a zero dot product.
	if got := New(1, 0, 0).Dot(New(0, 1, 0)); !almost(got, 0) {
		t.Errorf("Dot of perpendicular = %v, want 0", got)
	}
}

func TestCross(t *testing.T) {
	x := New(1, 0, 0)
	y := New(0, 1, 0)
	if got, want := x.Cross(y), New(0, 0, 1); !vecAlmost(got, want) {
		t.Errorf("x cross y = %+v, want %+v", got, want)
	}
	// Cross product is anti-commutative.
	if got, want := y.Cross(x), New(0, 0, -1); !vecAlmost(got, want) {
		t.Errorf("y cross x = %+v, want %+v", got, want)
	}
}

func TestLength(t *testing.T) {
	v := New(3, 4, 0)
	if got, want := v.LengthSquared(), 25.0; !almost(got, want) {
		t.Errorf("LengthSquared = %v, want %v", got, want)
	}
	if got, want := v.Length(), 5.0; !almost(got, want) {
		t.Errorf("Length = %v, want %v", got, want)
	}
}

func TestUnit(t *testing.T) {
	u := New(0, 3, 0).Unit()
	if got, want := u, New(0, 1, 0); !vecAlmost(got, want) {
		t.Errorf("Unit = %+v, want %+v", got, want)
	}
	if got := New(5, -2, 7).Unit().Length(); !almost(got, 1) {
		t.Errorf("Unit length = %v, want 1", got)
	}
}

func TestUnitZeroPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic normalizing zero vector, got none")
		}
	}()
	New(0, 0, 0).Unit()
}

func TestRandomInUnitSphere(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 1000; i++ {
		p := RandomInUnitSphere(rng)
		if p.LengthSquared() >= 1 {
			t.Fatalf("point outside unit sphere: %+v (len^2=%v)", p, p.LengthSquared())
		}
	}
}

func TestRandomUnitVector(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 1000; i++ {
		u := RandomUnitVector(rng)
		if math.Abs(u.Length()-1) > 1e-9 {
			t.Fatalf("vector not unit length: %+v (len=%v)", u, u.Length())
		}
	}
}

func TestNearZero(t *testing.T) {
	if !New(0, 0, 0).NearZero() {
		t.Error("zero vector should be near zero")
	}
	if !New(1e-9, -1e-9, 0).NearZero() {
		t.Error("tiny vector should be near zero")
	}
	if New(0.1, 0, 0).NearZero() {
		t.Error("0.1 vector should not be near zero")
	}
}

func TestRandomInUnitDisk(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 1000; i++ {
		p := RandomInUnitDisk(rng)
		if p.Z != 0 {
			t.Fatalf("disk point has non-zero Z: %+v", p)
		}
		if p.LengthSquared() >= 1 {
			t.Fatalf("disk point outside unit circle: %+v", p)
		}
	}
}
