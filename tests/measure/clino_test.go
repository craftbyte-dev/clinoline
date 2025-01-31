package measure_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
)

func TestParseClino(t *testing.T) {
	cases := []struct {
		in    string
		unit  measure.AngleUnit
		want  float64
		plumb measure.Plumb
	}{
		{"-05.0", measure.Degrees, -5, measure.NotPlumb},
		{"+12", measure.Degrees, 12, measure.NotPlumb},
		{"0", measure.Degrees, 0, measure.NotPlumb},
		{"90", measure.Degrees, 90, measure.NotPlumb},
		{"-100", measure.Grads, -90, measure.NotPlumb},
		{"100", measure.Percent, 45, measure.NotPlumb},
		{"-100", measure.Percent, -45, measure.NotPlumb},
		{"UP", measure.Degrees, 90, measure.PlumbUp},
		{"u", measure.Degrees, 90, measure.PlumbUp},
		{"Down", measure.Mils, -90, measure.PlumbDown},
		{"D", measure.Degrees, -90, measure.PlumbDown},
		{"level", measure.Degrees, 0, measure.NotPlumb},
		{"H", measure.Percent, 0, measure.NotPlumb},
	}
	for _, c := range cases {
		got, err := measure.ParseClino(c.in, c.unit)
		if err != nil {
			t.Errorf("ParseClino(%q): %v", c.in, err)
			continue
		}
		if !near(got.Degrees, c.want) || got.Plumb != c.plumb {
			t.Errorf("ParseClino(%q, %v) = %+v, want %v %v", c.in, c.unit, got, c.want, c.plumb)
		}
	}
}

func TestParseClinoRefuses(t *testing.T) {
	cases := []struct {
		in   string
		unit measure.AngleUnit
		want string
	}{
		{"", measure.Degrees, "empty"},
		{"91", measure.Degrees, "steeper"},
		{"-90.5", measure.Degrees, "steeper"},
		{"101", measure.Grads, "steeper"},
		{"10", measure.Mils, "mils"},
		{"up-ish", measure.Degrees, "unexpected"},
		{"--5", measure.Degrees, "unexpected"},
	}
	for _, c := range cases {
		_, err := measure.ParseClino(c.in, c.unit)
		if err == nil {
			t.Errorf("ParseClino(%q) accepted it", c.in)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("ParseClino(%q) = %v, want it to mention %q", c.in, err, c.want)
		}
	}
}

func TestClinoVerticalAndReverse(t *testing.T) {
	up, _ := measure.ParseClino("UP", measure.Degrees)
	if !up.IsVertical() || up.Reverse().Plumb != measure.PlumbDown || up.Reverse().Degrees != -90 {
		t.Errorf("UP reversed is %+v", up.Reverse())
	}
	down, _ := measure.ParseClino("DOWN", measure.Degrees)
	if down.Reverse().Plumb != measure.PlumbUp || down.Reverse().Degrees != 90 {
		t.Errorf("DOWN reversed is %+v", down.Reverse())
	}
	full, _ := measure.ParseClino("-90", measure.Degrees)
	if !full.IsVertical() || full.Plumb != measure.NotPlumb {
		t.Errorf("-90 is %+v", full)
	}
	slope, _ := measure.ParseClino("12.5", measure.Degrees)
	if slope.IsVertical() || slope.Reverse().Degrees != -12.5 {
		t.Errorf("12.5 is %+v and reversed %+v", slope, slope.Reverse())
	}
}

func TestClinoStrings(t *testing.T) {
	cases := map[string]string{"UP": "UP", "DOWN": "DOWN", "-5": "-5.0", "12.25": "+12.2", "0": "+0.0"}
	for in, want := range cases {
		c, err := measure.ParseClino(in, measure.Degrees)
		if err != nil {
			t.Fatal(err)
		}
		if c.String() != want {
			t.Errorf("%q prints as %q, want %q", in, c.String(), want)
		}
	}
	names := map[measure.Plumb]string{measure.NotPlumb: "inclined", measure.PlumbUp: "up", measure.PlumbDown: "down"}
	for p, want := range names {
		if p.String() != want {
			t.Errorf("%d names itself %q", p, p.String())
		}
	}
}
