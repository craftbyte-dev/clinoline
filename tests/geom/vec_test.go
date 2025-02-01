package geom_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
)

func TestVectorArithmetic(t *testing.T) {
	a := geom.Vec3{E: 1, N: 2, Z: 3}
	b := geom.Vec3{E: -4, N: 0.5, Z: 2}
	if got := a.Add(b); got != (geom.Vec3{E: -3, N: 2.5, Z: 5}) {
		t.Errorf("Add = %v", got)
	}
	if got := a.Sub(b); got != (geom.Vec3{E: 5, N: 1.5, Z: 1}) {
		t.Errorf("Sub = %v", got)
	}
	if got := a.Scale(2); got != (geom.Vec3{E: 2, N: 4, Z: 6}) {
		t.Errorf("Scale = %v", got)
	}
	if got := a.Neg(); got != (geom.Vec3{E: -1, N: -2, Z: -3}) {
		t.Errorf("Neg = %v", got)
	}
	if got := a.Dot(b); got != 3 {
		t.Errorf("Dot = %v", got)
	}
	if got := (geom.Vec3{E: 3, N: 4, Z: 12}).Len(); got != 13 {
		t.Errorf("Len = %v", got)
	}
	if got := (geom.Vec3{E: 3, N: 4, Z: 12}).HLen(); got != 5 {
		t.Errorf("HLen = %v", got)
	}
}

func TestBearingAndInclination(t *testing.T) {
	cases := []struct {
		v       geom.Vec3
		bearing float64
		incl    float64
	}{
		{geom.Vec3{N: 1}, 0, 0},
		{geom.Vec3{E: 1}, 90, 0},
		{geom.Vec3{N: -1}, 180, 0},
		{geom.Vec3{E: -1}, 270, 0},
		{geom.Vec3{E: 1, N: 1, Z: math.Sqrt2}, 45, 45},
		{geom.Vec3{E: -1, N: 1, Z: -math.Sqrt2}, 315, -45},
		{geom.Vec3{Z: 5}, 0, 90},
		{geom.Vec3{Z: -5}, 0, -90},
	}
	for _, c := range cases {
		if got := c.v.Bearing(); math.Abs(got-c.bearing) > 1e-9 {
			t.Errorf("%v bearing %v, want %v", c.v, got, c.bearing)
		}
		if got := c.v.Inclination(); math.Abs(got-c.incl) > 1e-9 {
			t.Errorf("%v inclination %v, want %v", c.v, got, c.incl)
		}
	}
}

func TestNearAndString(t *testing.T) {
	a := geom.Vec3{E: 1, N: 2, Z: 3}
	if !a.Near(geom.Vec3{E: 1.0005, N: 1.9995, Z: 3}, 0.001) {
		t.Error("not near")
	}
	if a.Near(geom.Vec3{E: 1, N: 2, Z: 3.01}, 0.001) {
		t.Error("near")
	}
	if got := a.String(); got != "(1.000, 2.000, 3.000)" {
		t.Errorf("String = %q", got)
	}
}
