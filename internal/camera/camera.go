// Package camera maps viewport coordinates to rays. In this phase the camera is
// fixed at the origin looking down -Z; a positionable camera arrives later.
package camera

import (
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

// Camera generates rays through a virtual viewport.
type Camera struct {
	origin     vec.Point3
	lowerLeft  vec.Point3
	horizontal vec.Vec3
	vertical   vec.Vec3
}

// New builds a camera for the given aspect ratio (width/height).
func New(aspect float64) Camera {
	viewportHeight := 2.0
	viewportWidth := aspect * viewportHeight
	focalLength := 1.0

	origin := vec.New(0, 0, 0)
	horizontal := vec.New(viewportWidth, 0, 0)
	vertical := vec.New(0, viewportHeight, 0)
	lowerLeft := origin.
		Sub(horizontal.Div(2)).
		Sub(vertical.Div(2)).
		Sub(vec.New(0, 0, focalLength))

	return Camera{origin: origin, lowerLeft: lowerLeft, horizontal: horizontal, vertical: vertical}
}

// Ray returns the ray through viewport coordinates (u, v), each in [0, 1], with
// (0,0) at the lower-left corner.
func (c Camera) Ray(u, v float64) ray.Ray {
	dir := c.lowerLeft.
		Add(c.horizontal.Scale(u)).
		Add(c.vertical.Scale(v)).
		Sub(c.origin)
	return ray.New(c.origin, dir)
}
