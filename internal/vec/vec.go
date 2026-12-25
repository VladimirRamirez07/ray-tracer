// Package vec provides a 3D vector type used throughout the ray tracer for
// points, directions and colors. Vec3 has value semantics: every operation
// returns a new vector and never mutates its receiver.
package vec

import (
	"math"
	"math/rand"
)

// Vec3 is a 3-component vector.
type Vec3 struct {
	X, Y, Z float64
}

// Point3 is a semantic alias for a position in 3D space.
type Point3 = Vec3

// New returns the vector (x, y, z).
func New(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

// Add returns v + w.
func (v Vec3) Add(w Vec3) Vec3 {
	return Vec3{v.X + w.X, v.Y + w.Y, v.Z + w.Z}
}

// Sub returns v - w.
func (v Vec3) Sub(w Vec3) Vec3 {
	return Vec3{v.X - w.X, v.Y - w.Y, v.Z - w.Z}
}

// Neg returns -v.
func (v Vec3) Neg() Vec3 {
	return Vec3{-v.X, -v.Y, -v.Z}
}

// Scale returns v multiplied by the scalar t.
func (v Vec3) Scale(t float64) Vec3 {
	return Vec3{v.X * t, v.Y * t, v.Z * t}
}

// Div returns v divided by the scalar t.
func (v Vec3) Div(t float64) Vec3 {
	return Vec3{v.X / t, v.Y / t, v.Z / t}
}

// Mul returns the component-wise (Hadamard) product of v and w. It is used for
// combining colors and attenuation.
func (v Vec3) Mul(w Vec3) Vec3 {
	return Vec3{v.X * w.X, v.Y * w.Y, v.Z * w.Z}
}

// Dot returns the dot product of v and w.
func (v Vec3) Dot(w Vec3) float64 {
	return v.X*w.X + v.Y*w.Y + v.Z*w.Z
}

// Cross returns the cross product v x w.
func (v Vec3) Cross(w Vec3) Vec3 {
	return Vec3{
		v.Y*w.Z - v.Z*w.Y,
		v.Z*w.X - v.X*w.Z,
		v.X*w.Y - v.Y*w.X,
	}
}

// LengthSquared returns the squared Euclidean length of v. Prefer it over
// Length when only comparing magnitudes, to avoid the square root.
func (v Vec3) LengthSquared() float64 {
	return v.Dot(v)
}

// Length returns the Euclidean length of v.
func (v Vec3) Length() float64 {
	return math.Sqrt(v.LengthSquared())
}

// Unit returns the unit-length vector pointing in the same direction as v. It
// panics if v has zero length, which has no defined direction.
func (v Vec3) Unit() Vec3 {
	l := v.Length()
	if l == 0 {
		panic("vec: cannot normalize a zero-length vector")
	}
	return v.Div(l)
}

// --- Random sampling helpers (added in phase 4) ---

// Random returns a vector whose components are each uniform in [min, max).
func Random(rng *rand.Rand, min, max float64) Vec3 {
	span := max - min
	return Vec3{
		min + span*rng.Float64(),
		min + span*rng.Float64(),
		min + span*rng.Float64(),
	}
}

// RandomInUnitSphere returns a uniformly distributed point strictly inside the
// unit sphere, using rejection sampling.
func RandomInUnitSphere(rng *rand.Rand) Vec3 {
	for {
		p := Random(rng, -1, 1)
		if p.LengthSquared() < 1 {
			return p
		}
	}
}

// RandomUnitVector returns a random unit-length direction (uniform on the unit
// sphere), used for Lambertian scattering.
func RandomUnitVector(rng *rand.Rand) Vec3 {
	for {
		p := RandomInUnitSphere(rng)
		if p.LengthSquared() > 1e-160 {
			return p.Unit()
		}
	}
}

// NearZero reports whether the vector is very close to zero in all components.
// It is used to catch degenerate scatter directions.
func (v Vec3) NearZero() bool {
	const s = 1e-8
	return math.Abs(v.X) < s && math.Abs(v.Y) < s && math.Abs(v.Z) < s
}

// RandomInUnitDisk returns a random point inside the unit disk on the XY plane
// (Z = 0), used for camera lens sampling (depth of field).
func RandomInUnitDisk(rng *rand.Rand) Vec3 {
	for {
		p := Vec3{-1 + 2*rng.Float64(), -1 + 2*rng.Float64(), 0}
		if p.LengthSquared() < 1 {
			return p
		}
	}
}
