// Package camera maps viewport coordinates to rays. The camera is positionable
// (look-from / look-at), has a configurable vertical field of view, and can
// simulate a finite-aperture lens to produce depth-of-field blur.
package camera

import (
	"math"
	"math/rand"

	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

// Config describes how to build a Camera.
type Config struct {
	LookFrom    vec.Point3 // eye position
	LookAt      vec.Point3 // point the camera is aimed at
	VUp         vec.Vec3   // "up" direction used to orient the camera roll
	VFOVDegrees float64    // vertical field of view, in degrees
	Aspect      float64    // width / height
	Aperture    float64    // lens diameter; 0 means a pinhole (no blur)
	FocusDist   float64    // distance to the plane in perfect focus
}

// Camera generates rays through a virtual viewport.
type Camera struct {
	origin     vec.Point3
	lowerLeft  vec.Point3
	horizontal vec.Vec3
	vertical   vec.Vec3
	u, v, w    vec.Vec3 // orthonormal camera basis
	lensRadius float64
}

// New builds a camera from the given configuration.
func New(cfg Config) Camera {
	theta := cfg.VFOVDegrees * math.Pi / 180
	h := math.Tan(theta / 2)
	viewportHeight := 2 * h
	viewportWidth := cfg.Aspect * viewportHeight

	w := cfg.LookFrom.Sub(cfg.LookAt).Unit()
	u := cfg.VUp.Cross(w).Unit()
	v := w.Cross(u)

	origin := cfg.LookFrom
	horizontal := u.Scale(viewportWidth * cfg.FocusDist)
	vertical := v.Scale(viewportHeight * cfg.FocusDist)
	lowerLeft := origin.
		Sub(horizontal.Div(2)).
		Sub(vertical.Div(2)).
		Sub(w.Scale(cfg.FocusDist))

	return Camera{
		origin:     origin,
		lowerLeft:  lowerLeft,
		horizontal: horizontal,
		vertical:   vertical,
		u:          u,
		v:          v,
		w:          w,
		lensRadius: cfg.Aperture / 2,
	}
}

// Ray returns the ray through viewport coordinates (s, t), each in [0, 1], with
// (0,0) at the lower-left corner. When the aperture is non-zero the ray starts
// from a random point on the lens, producing depth-of-field blur; rng supplies
// that sample.
func (c Camera) Ray(s, t float64, rng *rand.Rand) ray.Ray {
	var offset vec.Vec3
	if c.lensRadius > 0 {
		rd := vec.RandomInUnitDisk(rng).Scale(c.lensRadius)
		offset = c.u.Scale(rd.X).Add(c.v.Scale(rd.Y))
	}
	dir := c.lowerLeft.
		Add(c.horizontal.Scale(s)).
		Add(c.vertical.Scale(t)).
		Sub(c.origin).
		Sub(offset)
	return ray.New(c.origin.Add(offset), dir)
}
