// Package ray defines the Ray type: a half-line with an origin and a direction.
// Tracing a ray through the scene is the fundamental query of the renderer.
package ray

import "github.com/VladimirRamirez07/ray-tracer/internal/vec"

// Ray represents the parametric half-line P(t) = Origin + t*Direction for t >= 0.
type Ray struct {
	Origin    vec.Point3
	Direction vec.Vec3
}

// New returns a Ray with the given origin and direction.
func New(origin vec.Point3, direction vec.Vec3) Ray {
	return Ray{Origin: origin, Direction: direction}
}

// At returns the point along the ray at parameter t: Origin + t*Direction.
func (r Ray) At(t float64) vec.Point3 {
	return r.Origin.Add(r.Direction.Scale(t))
}
