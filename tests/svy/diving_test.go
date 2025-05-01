package svy_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/shot"
)

func TestDivingData(t *testing.T) {
	root := parse(t, `
data diving
a b 10 90 3.0 9.0
b c 5 0 9.0 6.0
units depth feet
c d 10 180 10 10
`)
	want := []geom.Vec3{{E: 8, Z: -6}, {N: 4, Z: 3}, {N: -10}}
	for i, w := range want {
		r, err := root.Legs[i].Reduce()
		if err != nil {
			t.Fatal(err)
		}
		if !r.Vector.Near(w, 1e-9) {
			t.Errorf("leg %d reduced to %v, want %v", i, r.Vector, w)
		}
	}
	if d := root.Legs[2].Depths; d == nil || math.Abs(d[0]-3.048) > 1e-9 {
		t.Errorf("feet depths %v", d)
	}
}

func TestDivingReorderedWithBacksAndCalibration(t *testing.T) {
	root := parse(t, `
data diving from to fromdepth todepth compass tape
calibrate depth scale 1.1
calibrate tape zero 0.5
a b 0 5 90/270 10.5
`)
	r, err := root.Legs[0].Reduce()
	if err != nil {
		t.Fatal(err)
	}
	// 10 m of tape, falling 5.5 m once the gauge is corrected
	if math.Abs(r.Vector.Len()-10) > 1e-9 || math.Abs(r.Vector.Z+5.5) > 1e-9 || math.Abs(r.Vector.Bearing()-90) > 1e-9 {
		t.Errorf("reduced %v", r.Vector)
	}
	if !r.Backsight.CompassCompared {
		t.Errorf("backsight %+v", r.Backsight)
	}
}

func TestDivingSlopeVarianceComesFromTheGauge(t *testing.T) {
	root := parse(t, "data diving\na b 10 0 5 5\nsd depth 0.01\nb c 10 0 5 5\n")
	loose, _ := root.Legs[0].Reduce()
	tight, _ := root.Legs[1].Reduce()
	// a level leg north: its height is uncertain only by the gauge
	if !(tight.Cov[2][2] < loose.Cov[2][2]/10) {
		t.Errorf("a better gauge gave %v against %v", tight.Cov[2][2], loose.Cov[2][2])
	}
	want := 2 * 0.1 * 0.1
	if math.Abs(loose.Cov[2][2]-want) > 1e-5 {
		t.Errorf("height variance %v, want about %v", loose.Cov[2][2], want)
	}
	if root.Legs[1].Settings.SD != (shot.SD{Depth: 0.01}) {
		t.Errorf("sd %+v", root.Legs[1].Settings.SD)
	}
}

func TestDivingClampsAGaugeThatOverReads(t *testing.T) {
	root := parse(t, "data diving\na b 5 0 0 5.05\n")
	r, err := root.Legs[0].Reduce()
	if err != nil || !r.Vector.Near(geom.Vec3{Z: -5}, 1e-6) {
		t.Errorf("got %v, %v", r.Vector, err)
	}
}

func TestDivingProblems(t *testing.T) {
	parseErr(t, "data diving\na b 5 0 0\n", 2, 1, "from, to, tape, compass, fromdepth, todepth, found 5 words")
	parseErr(t, "data diving\na b 5 0 x 1\n", 2, 9, "depth")
	parseErr(t, "data diving\na b 5 0 0 6\n", 2, 11, "changes by 6.00 m on a 5.00 m leg")
	parseErr(t, "data diving\na b 5 - 0 1\n", 2, 7, "needs a compass")
	parseErr(t, "data diving\na b 5 400 0 1\n", 2, 7, "full circle")
	parseErr(t, "data diving\na b 5 10/400 0 1\n", 2, 10, "full circle")
	parseErr(t, "data diving from to tape compass clino\n", 1, 34, "diving data has no clino field")
	parseErr(t, "data normal from to tape compass clino fromdepth\n", 1, 40, "normal data has no fromdepth field")
	parseErr(t, "data diving from to tape compass fromdepth\n", 1, 1, "needs the todepth field")
	parseErr(t, "data diving\na b 5 0/x 0 1\n", 2, 9, "bearing")
}

func TestDivingLegOfNoLength(t *testing.T) {
	root := parse(t, "data diving\na b 0 0 4 4\n")
	r, err := root.Legs[0].Reduce()
	if err != nil || r.Vector.Len() != 0 {
		t.Errorf("got %v, %v", r.Vector, err)
	}
}
