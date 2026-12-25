// Package vec provides a 3D vector type used throughout the ray tracer for
// points, directions and colors. Vec3 has value semantics: every operation
// returns a new vector and never mutates its receiver.
package vec

import "math"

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
