// Package material implements the surface materials the ray tracer supports:
// Lambertian (matte), Metal (reflective) and Dielectric (glass). Each satisfies
// the hit.Material interface.
package material

import (
	"math"
	"math/rand"

	"github.com/VladimirRamirez07/ray-tracer/internal/hit"
	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

// Lambertian is a matte material that scatters light in a cosine-weighted
// direction around the surface normal.
type Lambertian struct {
	Albedo vec.Vec3
}

// Scatter sends the ray off in a random direction near the normal, attenuated by
// the material's albedo.
func (m Lambertian) Scatter(in ray.Ray, rec hit.Record, rng *rand.Rand) (vec.Vec3, ray.Ray, bool) {
	dir := rec.Normal.Add(vec.RandomUnitVector(rng))
	if dir.NearZero() {
		dir = rec.Normal
	}
	return m.Albedo, ray.New(rec.P, dir), true
}

// Metal is a reflective material. Fuzz in [0,1] blurs the reflection.
type Metal struct {
	Albedo vec.Vec3
	Fuzz   float64
}

// NewMetal builds a Metal, clamping fuzz to [0,1].
func NewMetal(albedo vec.Vec3, fuzz float64) Metal {
	switch {
	case fuzz < 0:
		fuzz = 0
	case fuzz > 1:
		fuzz = 1
	}
	return Metal{Albedo: albedo, Fuzz: fuzz}
}

// Scatter reflects the ray about the surface normal, optionally perturbed by the
// fuzz factor. If the fuzzed ray points into the surface, it is absorbed.
func (m Metal) Scatter(in ray.Ray, rec hit.Record, rng *rand.Rand) (vec.Vec3, ray.Ray, bool) {
	reflected := reflect(in.Direction.Unit(), rec.Normal)
	dir := reflected.Add(vec.RandomInUnitSphere(rng).Scale(m.Fuzz))
	scattered := ray.New(rec.P, dir)
	return m.Albedo, scattered, scattered.Direction.Dot(rec.Normal) > 0
}

// Dielectric is a clear material (glass, water) that refracts light, reflecting
// it when refraction is impossible (total internal reflection) or probabilistically
// via the Schlick approximation.
type Dielectric struct {
	RefIdx float64 // index of refraction
}

// Scatter refracts or reflects the ray according to Snell's law and the Schlick
// approximation. Glass does not absorb, so attenuation is white.
func (d Dielectric) Scatter(in ray.Ray, rec hit.Record, rng *rand.Rand) (vec.Vec3, ray.Ray, bool) {
	attenuation := vec.New(1, 1, 1)
	ratio := d.RefIdx
	if rec.FrontFace {
		ratio = 1.0 / d.RefIdx
	}

	unitDir := in.Direction.Unit()
	cosTheta := math.Min(unitDir.Neg().Dot(rec.Normal), 1.0)
	sinTheta := math.Sqrt(1 - cosTheta*cosTheta)

	var dir vec.Vec3
	if ratio*sinTheta > 1.0 || reflectance(cosTheta, ratio) > rng.Float64() {
		dir = reflect(unitDir, rec.Normal)
	} else {
		dir = refract(unitDir, rec.Normal, ratio)
	}
	return attenuation, ray.New(rec.P, dir), true
}

// reflect returns v reflected about the unit normal n.
func reflect(v, n vec.Vec3) vec.Vec3 {
	return v.Sub(n.Scale(2 * v.Dot(n)))
}

// refract returns the direction of uv refracted through a surface with normal n,
// where etaiOverEtat is the ratio of the incident to transmitted indices.
func refract(uv, n vec.Vec3, etaiOverEtat float64) vec.Vec3 {
	cosTheta := math.Min(uv.Neg().Dot(n), 1.0)
	rOutPerp := uv.Add(n.Scale(cosTheta)).Scale(etaiOverEtat)
	rOutParallel := n.Scale(-math.Sqrt(math.Abs(1.0 - rOutPerp.LengthSquared())))
	return rOutPerp.Add(rOutParallel)
}

// reflectance is Schlick's approximation of the reflection coefficient.
func reflectance(cosine, refIdx float64) float64 {
	r0 := (1 - refIdx) / (1 + refIdx)
	r0 *= r0
	return r0 + (1-r0)*math.Pow(1-cosine, 5)
}
