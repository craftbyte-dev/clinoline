package svy_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/svy"
)

var table = []svy.Magnetic{
	{At: day("2000-01-01"), Declination: -3.0},
	{At: day("2010-01-01"), Declination: -1.8},
	{At: day("2020-01-01"), Declination: -0.6},
}

func TestDeclinationAtInterpolates(t *testing.T) {
	cases := map[string]float64{
		"2000-01-01": -3.0,
		"2010-01-01": -1.8,
		"2020-01-01": -0.6,
		"2015-01-01": -1.2,
		"1995-01-01": -3.6,
		"2025-01-01": 0.0,
	}
	for d, want := range cases {
		got, err := svy.DeclinationAt(table, day(d))
		if err != nil {
			t.Errorf("%s: %v", d, err)
			continue
		}
		if math.Abs(got-want) > 0.002 {
			t.Errorf("%s: %v, want %v", d, got, want)
		}
	}
}

func TestDeclinationAtRefuses(t *testing.T) {
	if _, err := svy.DeclinationAt(nil, day("2020-01-01")); err == nil || !strings.Contains(err.Error(), "no magnetic table") {
		t.Errorf("empty table gave %v", err)
	}
	if _, err := svy.DeclinationAt(table, day("1985-01-01")); err == nil || !strings.Contains(err.Error(), "ten years outside") {
		t.Errorf("too early gave %v", err)
	}
	if _, err := svy.DeclinationAt(table, day("2035-01-01")); err == nil {
		t.Error("too late was accepted")
	}
	one := table[:1]
	if got, err := svy.DeclinationAt(one, day("2005-06-01")); err != nil || got != -3 {
		t.Errorf("one entry gave %v, %v", got, err)
	}
	for _, d := range []string{"2012-01-01", "1985-01-01"} {
		if _, err := svy.DeclinationAt(one, day(d)); err == nil || !strings.Contains(err.Error(), "only magnetic entry") {
			t.Errorf("%s, far from one entry, gave %v", d, err)
		}
	}
}

func TestDeclinationAutoInAFile(t *testing.T) {
	root := parse(t, `
magnetic 2020-01-01 -0.6
magnetic 2000-01-01 -3.0
magnetic 2010-01-01 -1.8
declination auto
date 2015-01-01
a b 10 1.2 0
declination 5
b c 10 0 0
`)
	set := root.Legs[0].Settings
	if len(set.Magnetic) != 3 || !set.Magnetic[0].At.Equal(day("2000-01-01")) {
		t.Errorf("table not sorted: %+v", set.Magnetic)
	}
	r, err := root.Legs[0].Reduce()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.Vector.Bearing()) > 0.002 && math.Abs(r.Vector.Bearing()-360) > 0.002 {
		t.Errorf("1.2 magnetic in 2015 points %v true", r.Vector.Bearing())
	}
	r, _ = root.Legs[1].Reduce()
	if math.Abs(r.Vector.Bearing()-5) > 1e-9 {
		t.Errorf("a fixed declination after auto points %v", r.Vector.Bearing())
	}
}

func TestDeclinationAutoUsesEachSurveysDate(t *testing.T) {
	root := parse(t, `
magnetic 2000-01-01 -3.0
magnetic 2010-01-01 -1.8
declination auto
survey old
  date 2000-01-01
  a b 10 3 0
end
survey new
  date 2010-01-01
  a b 10 1.8 0
end
`)
	for _, s := range root.Surveys {
		r, err := s.Legs[0].Reduce()
		if err != nil || math.Abs(r.Vector.E) > 1e-6 {
			t.Errorf("%s points %v, %v", s.Name, r.Vector, err)
		}
	}
}

func TestMagneticProblems(t *testing.T) {
	parseErr(t, "magnetic 2000-01-01\n", 1, 1, "takes a date")
	parseErr(t, "magnetic 2000-13-01 1\n", 1, 10, "YYYY-MM-DD")
	parseErr(t, "magnetic 2000-01-01 x\n", 1, 21, "not a declination")
	parseErr(t, "magnetic 2000-01-01 1\nmagnetic 2000-01-01 2\n", 2, 10, "already has")
	parseErr(t, "declination auto\na b 1 0 0\n", 2, 1, "needs a date")
	parseErr(t, "declination auto\ndate 2020-01-01\na b 1 0 0\n", 3, 1, "no magnetic table")
	parseErr(t, "magnetic 2000-01-01 1\ndeclination auto\ndate 2020-01-01\na b 1 0 0\n", 4, 1, "only magnetic entry")
}
