package shot_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

func TestCalibrationApply(t *testing.T) {
	cases := []struct {
		c        shot.Calibration
		in, want float64
	}{
		{shot.Calibration{}, 12.4, 12.4},
		{shot.Calibration{Zero: 0.1}, 12.4, 12.3},
		{shot.Calibration{Scale: 1.01}, 10, 10.1},
		{shot.Calibration{Zero: 0.2, Scale: 2}, 1.2, 2},
		{shot.Calibration{Zero: -1.5}, 40, 41.5},
	}
	for _, c := range cases {
		if got := c.c.Apply(c.in); math.Abs(got-c.want) > tol {
			t.Errorf("%+v applied to %v = %v, want %v", c.c, c.in, got, c.want)
		}
	}
	if !(shot.Calibration{}).IsIdentity() || !(shot.Calibration{Scale: 1}).IsIdentity() {
		t.Error("no correction is not the identity")
	}
	if (shot.Calibration{Zero: 0.1}).IsIdentity() || (shot.Calibration{Scale: 0.99}).IsIdentity() {
		t.Error("a correction is the identity")
	}
}

func TestCorrect(t *testing.T) {
	var cs shot.Calibrations
	cs[shot.Tape] = shot.Calibration{Zero: 0.05}
	cs[shot.Compass] = shot.Calibration{Zero: 1.5}
	cs[shot.Clino] = shot.Calibration{Zero: -0.5}
	got := cs.Correct(reading(10.05, 0.5, 3))
	if math.Abs(got.Tape-10) > tol || math.Abs(got.Compass-359) > tol || math.Abs(got.Clino.Degrees-3.5) > tol {
		t.Errorf("corrected %+v", got)
	}
}

func TestCorrectBackUsesBackInstruments(t *testing.T) {
	var cs shot.Calibrations
	cs[shot.Compass] = shot.Calibration{Zero: 10}
	cs[shot.BackCompass] = shot.Calibration{Zero: -2}
	cs[shot.BackClino] = shot.Calibration{Zero: 1}
	got := cs.CorrectBack(reading(5, 100, 4))
	if math.Abs(got.Compass-102) > tol || math.Abs(got.Clino.Degrees-3) > tol {
		t.Errorf("back corrected %+v", got)
	}
}

func TestCorrectKeepsPlumbAndClamps(t *testing.T) {
	var cs shot.Calibrations
	cs[shot.Clino] = shot.Calibration{Zero: -2}
	cs[shot.Tape] = shot.Calibration{Zero: 0.3}
	up := shot.Reading{Tape: 0.2, Clino: measure.Clino{Degrees: 90, Plumb: measure.PlumbUp}}
	got := cs.Correct(up)
	if got.Clino != up.Clino || got.Tape != 0 {
		t.Errorf("plumbed leg corrected to %+v", got)
	}
	steep := cs.Correct(reading(5, 0, 89))
	if steep.Clino.Degrees != 90 {
		t.Errorf("89 with a zero of -2 gives %v", steep.Clino.Degrees)
	}
	cs[shot.Clino] = shot.Calibration{Zero: 2}
	if got := cs.Correct(reading(5, 0, -89)); got.Clino.Degrees != -90 {
		t.Errorf("-89 with a zero of 2 gives %v", got.Clino.Degrees)
	}
	none := shot.Reading{Tape: 4, Clino: measure.Clino{Degrees: 10}}
	cs[shot.Compass] = shot.Calibration{Zero: 5}
	if got := cs.Correct(none); got.HasCompass || got.Compass != 0 {
		t.Errorf("missing compass was corrected: %+v", got)
	}
}

func TestQuantityNames(t *testing.T) {
	cases := map[string]shot.Quantity{
		"tape": shot.Tape, "length": shot.Tape, "COMPASS": shot.Compass, "bearing": shot.Compass,
		"clino": shot.Clino, "gradient": shot.Clino, "backcompass": shot.BackCompass,
		"backclino": shot.BackClino, "depth": shot.Depth, " counter ": shot.Counter,
	}
	for in, want := range cases {
		got, err := shot.ParseQuantity(in)
		if err != nil || got != want {
			t.Errorf("ParseQuantity(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := shot.ParseQuantity("altimeter"); err == nil {
		t.Error("altimeter accepted")
	}
	if shot.BackClino.String() != "backclino" || shot.Quantity(99).String() != "quantity(99)" {
		t.Error("quantity names")
	}
}
