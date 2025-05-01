package svy_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
)

func TestCartesianData(t *testing.T) {
	root := parse(t, `
declination 30
data cartesian
a b 3 4 -12
data cartesian from to up north east
b c 1 -2 5
units tape feet
c d 10 0 -10
data normal
d e 10 0 0
`)
	// the third row is still in the order up, north, east
	want := []geom.Vec3{{E: 3, N: 4, Z: -12}, {E: 5, N: -2, Z: 1}, {E: -3.048, Z: 3.048}}
	for i, w := range want {
		r, err := root.Legs[i].Reduce()
		if err != nil {
			t.Fatal(err)
		}
		if !r.Vector.Near(w, 1e-9) {
			t.Errorf("leg %d reduced to %v, want %v", i, r.Vector, w)
		}
	}
	if l := root.Legs[0]; l.Fore.Tape != 13 {
		t.Errorf("tape %v", l.Fore.Tape)
	}
	r, _ := root.Legs[0].Reduce()
	if math.Abs(r.Cov[0][0]-0.0025-1e-6) > 1e-12 || r.Cov[0][1] != 0 {
		t.Errorf("covariance %v", r.Cov)
	}
	// the normal leg after it still turns by the declination
	r, _ = root.Legs[3].Reduce()
	if math.Abs(r.Vector.Bearing()-30) > 1e-9 {
		t.Errorf("normal leg points %v", r.Vector.Bearing())
	}
}

func TestCartesianProblems(t *testing.T) {
	parseErr(t, "data cartesian\na b 1 2\n", 2, 1, "from, to, east, north, up, found 4 words")
	parseErr(t, "data cartesian\na b 1 x 3\n", 2, 7, "north")
	parseErr(t, "data cartesian\na b 1 2 --3\n", 2, 9, "up")
	parseErr(t, "data cartesian from to east north\n", 1, 1, "needs the up field")
	parseErr(t, "data cartesian from to east north up tape\n", 1, 38, "cartesian data has no tape field")
}
