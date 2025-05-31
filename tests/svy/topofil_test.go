package svy_test

import (
	"math"
	"testing"
)

func TestTopofilData(t *testing.T) {
	root := parse(t, `
data topofil
calibrate tape zero 5
a b 102.4 114.8 090 -5
units counter feet
calibrate counter scale 1.02
b c 0 50 0 0
data topofil from to compass clino fromcount tocount
c d 180 UP 50 60
`)
	r, err := root.Legs[0].Reduce()
	if err != nil {
		t.Fatal(err)
	}
	// the tape's zero error has nothing to do with the counter
	if math.Abs(r.Vector.Len()-12.4) > 1e-9 || math.Abs(r.Vector.Bearing()-90) > 1e-9 {
		t.Errorf("first leg %v", r.Vector)
	}
	r, _ = root.Legs[1].Reduce()
	if math.Abs(r.Vector.Len()-50*0.3048*1.02) > 1e-9 {
		t.Errorf("second leg %v long", r.Vector.Len())
	}
	r, _ = root.Legs[2].Reduce()
	if math.Abs(r.Vector.Z-10*0.3048*1.02) > 1e-9 || r.Vector.HLen() > 1e-9 {
		t.Errorf("third leg %v", r.Vector)
	}
	if c := root.Legs[0].Counts; c == nil || c[0] != 102.4 {
		t.Errorf("counts %v", c)
	}
}

func TestTopofilProblems(t *testing.T) {
	parseErr(t, "data topofil\na b 10 x 0 0\n", 2, 8, "not a counter reading")
	parseErr(t, "data topofil\na b -1 4 0 0\n", 2, 5, "not a counter reading")
	parseErr(t, "data topofil\na b 20 10 0 0\n", 2, 8, "went back from 20 to 10")
	parseErr(t, "data topofil\na b 0 2000 0 0\n", 2, 7, "too long")
	parseErr(t, "data topofil\na b 0 10 0\n", 2, 1, "from, to, fromcount, tocount, compass, clino")
	parseErr(t, "data topofil from to fromcount tocount compass clino tape\n", 1, 54, "topofil data has no tape field")
	parseErr(t, "data topofil\na b 0 10 400 0\n", 2, 10, "full circle")
}
