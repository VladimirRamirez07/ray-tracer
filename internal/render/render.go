// Package render turns rays into colors and colors into an image. In this phase
// it has no scene geometry yet: every ray simply returns the background sky, so
// the output is a smooth vertical gradient produced by tracing one ray per
// pixel through a fixed camera.
package render

import (
	"github.com/VladimirRamirez07/ray-tracer/internal/ppm"
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

var (
	skyTop     = vec.New(0.5, 0.7, 1.0) // light blue, toward the top
	skyHorizon = vec.New(1.0, 1.0, 1.0) // white, toward the horizon
)

// Sky returns the background color for a ray: a vertical gradient that blends
// from white at the horizon to light blue overhead, based on the ray's
// direction.
func Sky(r ray.Ray) vec.Vec3 {
	unit := r.Direction.Unit()
	t := 0.5 * (unit.Y + 1.0)
	return skyHorizon.Scale(1 - t).Add(skyTop.Scale(t))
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

// RenderSky renders the background gradient at the given resolution using a
// fixed camera placed at the origin and looking down the -Z axis.
func RenderSky(width, height int) *ppm.Image {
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
			img.Set(x, y, ToPPMColor(Sky(ray.New(origin, dir))))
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
