// Package render turns rays into colors and colors into an image. It traces one
// ray per pixel through a fixed camera; rays that hit scene geometry are shaded
// by their surface normal, and rays that miss return the background sky.
package render

import (
	"math"

	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/ppm"
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

var (
	skyTop     = vec.New(0.5, 0.7, 1.0) // light blue, toward the top
	skyHorizon = vec.New(1.0, 1.0, 1.0) // white, toward the horizon
)

// Sky returns the background color for a ray: a vertical gradient from white at
// the horizon to light blue overhead.
func Sky(r ray.Ray) vec.Vec3 {
	unit := r.Direction.Unit()
	t := 0.5 * (unit.Y + 1.0)
	return skyHorizon.Scale(1 - t).Add(skyTop.Scale(t))
}

// RayColor returns the color seen along a ray. If the ray hits the world, the
// surface is shaded by mapping its unit normal from [-1,1] to [0,1] per channel;
// otherwise the background sky is returned.
func RayColor(r ray.Ray, world hit.Hittable) vec.Vec3 {
	if rec, ok := world.Hit(r, 0, math.Inf(1)); ok {
		return rec.Normal.Add(vec.New(1, 1, 1)).Scale(0.5)
	}
	return Sky(r)
}

// ToPPMColor converts a color with components in [0,1] to an 8-bit RGB color,
// clamping any out-of-range component.
func ToPPMColor(c vec.Vec3) ppm.Color {
	return ppm.Color{R: toByte(c.X), G: toByte(c.Y), B: toByte(c.Z)}
}

func toByte(v float64) uint8 {
	switch {
	case v < 0:
		v = 0
	case v > 1:
		v = 1
	}
	return uint8(255.999 * v)
}

// Render renders the given world at the requested resolution using a fixed
// camera at the origin looking down the -Z axis.
func Render(width, height int, world hit.Hittable) *ppm.Image {
	img := ppm.New(width, height)

	aspect := float64(width) / float64(height)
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

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			u := fraction(x, width)
			// Image rows go top-to-bottom, but the viewport's +Y points up,
			// so the vertical coordinate is flipped.
			v := 1.0 - fraction(y, height)
			dir := lowerLeft.
				Add(horizontal.Scale(u)).
				Add(vertical.Scale(v)).
				Sub(origin)
			img.Set(x, y, ToPPMColor(RayColor(ray.New(origin, dir), world)))
		}
	}
	return img
}

// fraction maps an index in [0, size) to [0, 1], guarding the single-pixel case.
func fraction(index, size int) float64 {
	if size == 1 {
		return 0
	}
	return float64(index) / float64(size-1)
}
