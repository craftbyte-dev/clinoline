package shot_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

const tol = 1e-9

func reading(tape, compass, clino float64) shot.Reading {
	return shot.Reading{Tape: tape, Compass: compass, HasCompass: true, Clino: measure.Clino{Degrees: clino}}
}

func TestVectorCardinal(t *testing.T) {
	cases := []struct {
		bearing, incl float64
		want          geom.Vec3
	}{
		{0, 0, geom.Vec3{N: 10}},
		{90, 0, geom.Vec3{E: 10}},
		{180, 0, geom.Vec3{N: -10}},
		{270, 0, geom.Vec3{E: -10}},
		{0, 90, geom.Vec3{Z: 10}},
		{0, -30, geom.Vec3{N: 10 * math.Sqrt(3) / 2, Z: -5}},
	}
	for _, c := range cases {
		if got := shot.Vector(10, c.bearing, c.incl); !got.Near(c.want, tol) {
			t.Errorf("Vector(10, %v, %v) = %v, want %v", c.bearing, c.incl, got, c.want)
		}
	}
}

func TestVectorKeepsLength(t *testing.T) {
	for _, b := range []float64{0, 13, 141.5, 222, 359.9} {
		for _, c := range []float64{-89, -12, 0, 33, 89} {
			v := shot.Vector(12.4, b, c)
			if math.Abs(v.Len()-12.4) > tol {
				t.Errorf("Vector(12.4, %v, %v) has length %v", b, c, v.Len())
			}
			if math.Abs(v.Bearing()-b) > 1e-6 || math.Abs(v.Inclination()-c) > 1e-6 {
				t.Errorf("Vector(12.4, %v, %v) points %v at %v", b, c, v.Bearing(), v.Inclination())
			}
		}
	}
}

func TestReadingVectorTurns(t *testing.T) {
	r := reading(10, 358, 0)
	v, err := r.Vector(2)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Near(geom.Vec3{N: 10}, tol) {
		t.Errorf("358 turned by 2 gives %v", v)
	}
	v, _ = reading(10, 5, 0).Vector(-5)
	if !v.Near(geom.Vec3{N: 10}, tol) {
		t.Errorf("5 turned by -5 gives %v", v)
	}
}

func TestReadingVectorPlumbed(t *testing.T) {
	up := shot.Reading{Tape: 7.5, Clino: measure.Clino{Degrees: 90, Plumb: measure.PlumbUp}}
	if v, err := up.Vector(3); err != nil || v != (geom.Vec3{Z: 7.5}) {
		t.Errorf("up gives %v, %v", v, err)
	}
	down := shot.Reading{Tape: 7.5, Compass: 123, HasCompass: true, Clino: measure.Clino{Degrees: -90, Plumb: measure.PlumbDown}}
	if v, err := down.Vector(3); err != nil || v != (geom.Vec3{Z: -7.5}) {
		t.Errorf("down gives %v, %v", v, err)
	}
	vertical := shot.Reading{Tape: 4, Clino: measure.Clino{Degrees: -90}}
	if v, err := vertical.Vector(0); err != nil || !v.Near(geom.Vec3{Z: -4}, tol) {
		t.Errorf("-90 with no compass gives %v, %v", v, err)
	}
}

func TestReadingVectorNeedsCompass(t *testing.T) {
	r := shot.Reading{Tape: 4, Clino: measure.Clino{Degrees: 10}}
	if _, err := r.Vector(0); !errors.Is(err, shot.ErrNoCompass) {
		t.Errorf("got %v", err)
	}
}

func TestReverse(t *testing.T) {
	r := reading(10, 300, -12).Reverse()
	if math.Abs(r.Compass-120) > tol || r.Clino.Degrees != 12 || r.Tape != 10 {
		t.Errorf("reversed %+v", r)
	}
	fore, _ := reading(10, 300, -12).Vector(0)
	back, _ := r.Vector(0)
	if !fore.Add(back).Near(geom.Vec3{}, tol) {
		t.Errorf("a leg and its reverse sum to %v", fore.Add(back))
	}
	up := shot.Reading{Tape: 3, Clino: measure.Clino{Degrees: 90, Plumb: measure.PlumbUp}}
	if got := up.Reverse(); got.HasCompass || got.Clino.Plumb != measure.PlumbDown {
		t.Errorf("up reversed %+v", got)
	}
}
