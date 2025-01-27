package measure_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestParseLength(t *testing.T) {
	cases := []struct {
		in   string
		unit measure.LengthUnit
		want float64
	}{
		{"12.40", measure.Metres, 12.4},
		{" 3 ", measure.Metres, 3},
		{"10", measure.Feet, 3.048},
		{"10", measure.Yards, 9.144},
		{"12.4m", measure.Feet, 12.4},
		{"40ft", measure.Metres, 12.192},
		{"12'", measure.Metres, 3.6576},
		{"12'6", measure.Metres, 3.81},
		{"12'6\"", measure.Metres, 3.81},
		{"0'3.5\"", measure.Metres, 0.0889},
		{"+2.5", measure.Metres, 2.5},
		{".5", measure.Metres, 0.5},
		{"0", measure.Metres, 0},
	}
	for _, c := range cases {
		got, err := measure.ParseLength(c.in, c.unit)
		if err != nil {
			t.Errorf("ParseLength(%q): %v", c.in, err)
			continue
		}
		if !near(got, c.want) {
			t.Errorf("ParseLength(%q, %v) = %v, want %v", c.in, c.unit, got, c.want)
		}
	}
}

func TestParseLengthRefuses(t *testing.T) {
	cases := map[string]string{
		"":       "empty",
		"  ":     "empty",
		"abc":    "unexpected",
		"1e3":    "unexpected",
		"0x10":   "unexpected",
		"Inf":    "unexpected",
		"NaN":    "unexpected",
		"1.2.3":  "not a number",
		".":      "not a number",
		"-":      "not a number",
		"-4":     "negative",
		"1001":   "longer than",
		"12'14":  "a foot or more",
		"12.5'6": "whole",
		"'6":     "empty",
		"12'x":   "unexpected",
		"5-":     "unexpected",
	}
	for in, want := range cases {
		_, err := measure.ParseLength(in, measure.Metres)
		if err == nil {
			t.Errorf("ParseLength(%q) accepted it", in)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("ParseLength(%q) = %v, want it to mention %q", in, err, want)
		}
	}
}

func TestLengthUnitRoundTrip(t *testing.T) {
	for _, u := range []measure.LengthUnit{measure.Metres, measure.Feet, measure.Yards} {
		for _, v := range []float64{0, 1, 12.345, 999} {
			if got := u.From(u.Metres(v)); !near(got, v) {
				t.Errorf("%v: %v came back as %v", u, v, got)
			}
		}
	}
}

func TestParseLengthUnit(t *testing.T) {
	cases := map[string]measure.LengthUnit{
		"metres": measure.Metres, "M": measure.Metres, "meters": measure.Metres,
		"feet": measure.Feet, " ft ": measure.Feet, "Foot": measure.Feet,
		"yards": measure.Yards, "yd": measure.Yards,
	}
	for in, want := range cases {
		got, err := measure.ParseLengthUnit(in)
		if err != nil || got != want {
			t.Errorf("ParseLengthUnit(%q) = %v, %v, want %v", in, got, err, want)
		}
		if got.String() != want.String() {
			t.Errorf("%v names itself %q", want, got.String())
		}
	}
	if _, err := measure.ParseLengthUnit("fathoms"); err == nil {
		t.Error("fathoms accepted")
	}
}

func TestFormatLength(t *testing.T) {
	if got := measure.FormatLength(3.048, measure.Feet, 1); got != "10.0" {
		t.Errorf("got %q", got)
	}
	if got := measure.FormatLength(12.3456, measure.Metres, 2); got != "12.35" {
		t.Errorf("got %q", got)
	}
}
