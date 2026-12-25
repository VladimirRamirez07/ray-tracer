// Package hit defines the scene geometry the renderer can intersect: the
// Hittable interface, a hit Record describing an intersection, a List that
// groups objects into a world, and the Sphere primitive.
package hit

import (
	"math"

	"github.com/VladimirRamirez07/ray-tracer/internal/ray"
	"github.com/VladimirRamirez07/ray-tracer/internal/vec"
)

// Record describes where and how a ray met a surface.
type Record struct {
	T         float64    // ray parameter at the intersection
	P         vec.Point3 // intersection point
	Normal    vec.Vec3   // unit normal, always facing against the ray
	FrontFace bool       // true if the ray hit the outer side of the surface
}

// SetFaceNormal stores the normal so it always points against the incoming ray,
// recording on which side the hit occurred. outward must be a unit vector
// pointing out of the surface.
func (rec *Record) SetFaceNormal(r ray.Ray, outward vec.Vec3) {
	rec.FrontFace = r.Direction.Dot(outward) < 0
	if rec.FrontFace {
		rec.Normal = outward
	} else {
		rec.Normal = outward.Neg()
	}
}

// Hittable is anything a ray can intersect within the parameter range
// [tMin, tMax]. It returns the closest hit in that range, if any.
type Hittable interface {
	Hit(r ray.Ray, tMin, tMax float64) (Record, bool)
}

// List is a collection of hittable objects treated as one world.
type List struct {
	Objects []Hittable
}

// Add appends an object to the world.
func (l *List) Add(h Hittable) {
	l.Objects = append(l.Objects, h)
}

// Hit returns the closest intersection among all objects in [tMin, tMax].
func (l *List) Hit(r ray.Ray, tMin, tMax float64) (Record, bool) {
	var rec Record
	hitAnything := false
	closest := tMax
	for _, obj := range l.Objects {
		if candidate, ok := obj.Hit(r, tMin, closest); ok {
			hitAnything = true
			closest = candidate.T
			rec = candidate
		}
	}
	return rec, hitAnything
}

// Sphere is a sphere defined by its center and radius.
type Sphere struct {
	Center vec.Point3
	Radius float64
}

// Hit solves the ray-sphere quadratic and returns the nearest root within
// [tMin, tMax].
func (s Sphere) Hit(r ray.Ray, tMin, tMax float64) (Record, bool) {
	oc := r.Origin.Sub(s.Center)
	a := r.Direction.LengthSquared()
	halfB := oc.Dot(r.Direction)
	c := oc.LengthSquared() - s.Radius*s.Radius
	discriminant := halfB*halfB - a*c
	if discriminant < 0 {
		return Record{}, false
	}
	sqrtd := math.Sqrt(discriminant)

	// Find the nearest root in the acceptable range.
	root := (-halfB - sqrtd) / a
	if root < tMin || root > tMax {
		root = (-halfB + sqrtd) / a
		if root < tMin || root > tMax {
			return Record{}, false
		}
	}

	var rec Record
	rec.T = root
	rec.P = r.At(root)
	outward := rec.P.Sub(s.Center).Div(s.Radius)
	rec.SetFaceNormal(r, outward)
	return rec, true
}
