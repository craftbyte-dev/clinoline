package measure_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
)

func TestParseBearing(t *testing.T) {
	cases := []struct {
		in   string
		unit measure.AngleUnit
		want float64
	}{
		{"041.5", measure.Degrees, 41.5},
		{"0", measure.Degrees, 0},
		{"360", measure.Degrees, 0},
		{"359.9", measure.Degrees, 359.9},
		{"100", measure.Grads, 90},
		{"400", measure.Grads, 0},
		{"1600", measure.Mils, 90},
		{"41:30", measure.Degrees, 41.5},
		{"41:30", measure.Grads, 41.5},
		{"N41.5E", measure.Degrees, 41.5},
		{"n41.5e", measure.Mils, 41.5},
		{"S10E", measure.Degrees, 170},
		{"S10W", measure.Degrees, 190},
		{"N10W", measure.Degrees, 350},
		{"N0E", measure.Degrees, 0},
		{"S90W", measure.Degrees, 270},
	}
	for _, c := range cases {
		got, err := measure.ParseBearing(c.in, c.unit)
		if err != nil {
			t.Errorf("ParseBearing(%q): %v", c.in, err)
			continue
		}
		if !near(got, c.want) {
			t.Errorf("ParseBearing(%q, %v) = %v, want %v", c.in, c.unit, got, c.want)
		}
	}
}

func TestParseBearingRefuses(t *testing.T) {
	cases := []struct {
		in   string
		unit measure.AngleUnit
		want string
	}{
		{"", measure.Degrees, "empty"},
		{"12", measure.Percent, "percent"},
		{"-5", measure.Degrees, "negative"},
		{"361", measure.Degrees, "full circle"},
		{"401", measure.Grads, "full circle"},
		{"NE", measure.Degrees, "between the letters"},
		{"N45X", measure.Degrees, "E or W"},
		{"N95E", measure.Degrees, "between 0 and 90"},
		{"Nx5E", measure.Degrees, "unexpected"},
		{"41:60", measure.Degrees, "minutes"},
		{"41.5:10", measure.Degrees, "whole"},
		{"x:10", measure.Degrees, "unexpected"},
		{"41:", measure.Degrees, "empty"},
		{"east", measure.Degrees, "unexpected"},
	}
	for _, c := range cases {
		_, err := measure.ParseBearing(c.in, c.unit)
		if err == nil {
			t.Errorf("ParseBearing(%q) accepted it", c.in)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("ParseBearing(%q) = %v, want it to mention %q", c.in, err, c.want)
		}
	}
}

func TestAngleUnitRoundTrip(t *testing.T) {
	for _, u := range []measure.AngleUnit{measure.Degrees, measure.Grads, measure.Mils, measure.Percent} {
		for _, d := range []float64{0, 12.5, 45, 89} {
			if got := u.Degrees(u.From(d)); !near(got, d) {
				t.Errorf("%v: %v came back as %v", u, d, got)
			}
		}
	}
	if got := measure.Percent.Degrees(100); !near(got, 45) {
		t.Errorf("100 percent is %v degrees", got)
	}
}

func TestParseAngleUnit(t *testing.T) {
	cases := map[string]measure.AngleUnit{
		"degrees": measure.Degrees, "DEG": measure.Degrees,
		"grads": measure.Grads, "gon": measure.Grads,
		"mils": measure.Mils, "%": measure.Percent, "percent": measure.Percent,
	}
	for in, want := range cases {
		got, err := measure.ParseAngleUnit(in)
		if err != nil || got != want || got.String() != want.String() {
			t.Errorf("ParseAngleUnit(%q) = %v, %v, want %v", in, got, err, want)
		}
	}
	if _, err := measure.ParseAngleUnit("radians"); err == nil {
		t.Error("radians accepted")
	}
}

func TestNormaliseAndDifference(t *testing.T) {
	norm := map[float64]float64{-10: 350, 370: 10, 720: 0, -360: 0, 0: 0, 359.5: 359.5}
	for in, want := range norm {
		if got := measure.Normalise(in); !near(got, want) {
			t.Errorf("Normalise(%v) = %v", in, got)
		}
	}
	// a value a hair below zero must not round up to 360
	if got := measure.Normalise(-1e-15); got >= 360 || got < 0 {
		t.Errorf("Normalise(-1e-15) = %v", got)
	}
	diff := []struct{ a, b, want float64 }{
		{359, 1, 2}, {1, 359, -2}, {0, 180, 180}, {180, 0, 180}, {90, 270, 180}, {10, 20, 10}, {350, 10, 20},
	}
	for _, c := range diff {
		if got := measure.Difference(c.a, c.b); !near(got, c.want) {
			t.Errorf("Difference(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
