// Package shot turns the readings taken on one survey leg into the
// displacement between its two stations.
package shot

import (
	"errors"
	"math"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
)

// Reading is one leg as it was read, already converted to metres and
// degrees but before any correction for the instruments or for magnetic
// north.
type Reading struct {
	// Tape is the slope distance in metres.
	Tape float64
	// Compass is the magnetic bearing in degrees. It is ignored on a
	// plumbed leg and must be present on any other.
	Compass    float64
	HasCompass bool
	// Clino is the angle of the leg.
	Clino measure.Clino
}

// ErrNoCompass is returned for a leg that is neither plumbed nor level by
// declaration but has no bearing.
var ErrNoCompass = errors.New("leg has no compass reading and is not plumbed")

// Vector is the displacement of a leg of the given slope length, true
// bearing and inclination.
func Vector(tape, bearing, inclination float64) geom.Vec3 {
	b := bearing * math.Pi / 180
	c := inclination * math.Pi / 180
	h := tape * math.Cos(c)
	return geom.Vec3{E: h * math.Sin(b), N: h * math.Cos(b), Z: tape * math.Sin(c)}
}

// Vector reduces the reading, with the bearing turned by the given number
// of degrees to bring it from magnetic to the north the survey is drawn to.
func (r Reading) Vector(turn float64) (geom.Vec3, error) {
	switch r.Clino.Plumb {
	case measure.PlumbUp:
		return geom.Vec3{Z: r.Tape}, nil
	case measure.PlumbDown:
		return geom.Vec3{Z: -r.Tape}, nil
	}
	if !r.HasCompass {
		if r.Clino.Degrees == 90 || r.Clino.Degrees == -90 {
			return Vector(r.Tape, 0, r.Clino.Degrees), nil
		}
		return geom.Vec3{}, ErrNoCompass
	}
	return Vector(r.Tape, measure.Normalise(r.Compass+turn), r.Clino.Degrees), nil
}

// Reverse is the same leg read from its other end with ordinary
// instruments: the bearing swings round by 180 and the clino changes sign.
func (r Reading) Reverse() Reading {
	out := r
	if r.HasCompass {
		out.Compass = measure.Normalise(r.Compass + 180)
	}
	out.Clino = r.Clino.Reverse()
	return out
}
