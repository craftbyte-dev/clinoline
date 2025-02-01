// Package geom holds the small amount of linear algebra a survey needs:
// three dimensional vectors in east, north and up, and 3 by 3 matrices
// for the covariance of a leg.
package geom

import (
	"fmt"
	"math"
)

// Vec3 is a displacement or a position in metres, east, north and up.
type Vec3 struct {
	E, N, Z float64
}

// Add returns v + w.
func (v Vec3) Add(w Vec3) Vec3 { return Vec3{v.E + w.E, v.N + w.N, v.Z + w.Z} }

// Sub returns v - w.
func (v Vec3) Sub(w Vec3) Vec3 { return Vec3{v.E - w.E, v.N - w.N, v.Z - w.Z} }

// Scale returns v times k.
func (v Vec3) Scale(k float64) Vec3 { return Vec3{v.E * k, v.N * k, v.Z * k} }

// Neg returns -v.
func (v Vec3) Neg() Vec3 { return Vec3{-v.E, -v.N, -v.Z} }

// Dot is the scalar product.
func (v Vec3) Dot(w Vec3) float64 { return v.E*w.E + v.N*w.N + v.Z*w.Z }

// Len is the straight line length.
func (v Vec3) Len() float64 { return math.Sqrt(v.Dot(v)) }

// HLen is the length projected onto the horizontal.
func (v Vec3) HLen() float64 { return math.Hypot(v.E, v.N) }

// Bearing is the direction of the horizontal part in degrees from north,
// clockwise. A vertical vector has no bearing and gives 0.
func (v Vec3) Bearing() float64 {
	if v.E == 0 && v.N == 0 {
		return 0
	}
	b := math.Atan2(v.E, v.N) * 180 / math.Pi
	if b < 0 {
		b += 360
	}
	return b
}

// Inclination is the angle above the horizontal in degrees.
func (v Vec3) Inclination() float64 {
	return math.Atan2(v.Z, v.HLen()) * 180 / math.Pi
}

// Near reports whether every component of v and w agrees within tol.
func (v Vec3) Near(w Vec3, tol float64) bool {
	return math.Abs(v.E-w.E) <= tol && math.Abs(v.N-w.N) <= tol && math.Abs(v.Z-w.Z) <= tol
}

func (v Vec3) String() string {
	return fmt.Sprintf("(%.3f, %.3f, %.3f)", v.E, v.N, v.Z)
}
