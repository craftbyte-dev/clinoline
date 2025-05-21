package svy_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/shot"
)

func TestReduceGivesCovariance(t *testing.T) {
	root := parse(t, "a b 10 0 0\nsd tape 0.01 compass 0.5\nb c 10 0 0\n")
	first, err := root.Legs[0].Reduce()
	if err != nil {
		t.Fatal(err)
	}
	second, _ := root.Legs[1].Reduce()
	// a leg running north is uncertain east by the compass and north by the tape
	if !(second.Cov[0][0] < first.Cov[0][0]) || !(second.Cov[1][1] < first.Cov[1][1]) {
		t.Errorf("tighter instruments gave %v against %v", second.Cov, first.Cov)
	}
	if math.Abs(first.Cov[1][1]-0.0025) > 2e-6 {
		t.Errorf("default tape variance %v", first.Cov[1][1])
	}
	if math.Abs(second.Cov[2][2]-first.Cov[2][2]) > 1e-12 {
		t.Errorf("the clino was left alone but its variance moved")
	}
	if s := root.Legs[1].Settings.SD; s != (shot.SD{Tape: 0.01, Compass: 0.5}) {
		t.Errorf("sd %+v", s)
	}
	root = parse(t, "sd clino 0.25\nsd tape 0.02\na b 1 0 0\n")
	if s := root.Legs[0].Settings.SD; s != (shot.SD{Tape: 0.02, Clino: 0.25}) {
		t.Errorf("sd lines did not add up: %+v", s)
	}
}

func TestReduceAveragedBacksightIsTighter(t *testing.T) {
	root := parse(t, "a b 10 30 5\nb c 10 30/210 5/-5\nc d 10 30 5/-5\n")
	plain, _ := root.Legs[0].Reduce()
	both, _ := root.Legs[1].Reduce()
	clinoOnly, _ := root.Legs[2].Reduce()
	if !(both.Cov.Trace() < plain.Cov.Trace()) {
		t.Errorf("a full backsight did not tighten the leg: %v against %v", both.Cov.Trace(), plain.Cov.Trace())
	}
	// the back clino tightens the height but leaves the sideways spread
	if !(clinoOnly.Cov.Trace() < plain.Cov.Trace() && clinoOnly.Cov.Trace() > both.Cov.Trace()) {
		t.Errorf("traces: plain %v, clino only %v, both %v", plain.Cov.Trace(), clinoOnly.Cov.Trace(), both.Cov.Trace())
	}
	if !both.Backsight.CompassCompared || clinoOnly.Backsight.CompassCompared || both.Reading.Compass != 30 {
		t.Errorf("reduced %+v", both)
	}
}

func TestReduceCovarianceFollowsDeclination(t *testing.T) {
	root := parse(t, "a b 10 0 0\ndeclination 90\nb c 10 0 0\n")
	north, _ := root.Legs[0].Reduce()
	east, _ := root.Legs[1].Reduce()
	// turned to run east, the tape error is now in the east column
	if math.Abs(east.Cov[0][0]-north.Cov[1][1]) > 1e-12 || math.Abs(east.Cov[1][1]-north.Cov[0][0]) > 1e-12 {
		t.Errorf("north %v, east %v", north.Cov, east.Cov)
	}
}

func TestSDProblems(t *testing.T) {
	parseErr(t, "sd tape\n", 1, 1, "standard deviation")
	parseErr(t, "sd tape 1 compass\n", 1, 1, "standard deviation")
	parseErr(t, "sd tape 0\n", 1, 9, "not a standard deviation")
	parseErr(t, "sd tape x\n", 1, 9, "not a standard deviation")
	parseErr(t, "sd tape 1 tape 2\n", 1, 11, "twice")
	parseErr(t, "sd altimeter 1\n", 1, 4, "expected tape, compass, clino or depth")
}
