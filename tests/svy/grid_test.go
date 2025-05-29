package svy_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
)

func TestGridConvergence(t *testing.T) {
	root := parse(t, "declination 2\ngrid convergence -1.5\na b 10 0 0\ngrid convergence 0\nb c 10 0 0\n")
	r, err := root.Legs[0].Reduce()
	if err != nil {
		t.Fatal(err)
	}
	// magnetic 0 is true 2, and grid north lies 1.5 west of true, so 3.5
	if math.Abs(r.Vector.Bearing()-3.5) > 1e-9 {
		t.Errorf("bearing %v", r.Vector.Bearing())
	}
	r, _ = root.Legs[1].Reduce()
	if math.Abs(r.Vector.Bearing()-2) > 1e-9 {
		t.Errorf("bearing after the convergence is cleared %v", r.Vector.Bearing())
	}
}

func TestGridScale(t *testing.T) {
	root := parse(t, "grid scale 0.9996\na b 10 90 30\n")
	r, err := root.Legs[0].Reduce()
	if err != nil {
		t.Fatal(err)
	}
	want := geom.Vec3{E: 10 * math.Cos(math.Pi/6) * 0.9996, Z: 5}
	if !r.Vector.Near(want, 1e-9) {
		t.Errorf("vector %v, want %v", r.Vector, want)
	}
	plain := parse(t, "a b 10 90 30\n")
	p, _ := plain.Legs[0].Reduce()
	if math.Abs(r.Cov[0][0]-p.Cov[0][0]*0.9996*0.9996) > 1e-12 || r.Cov[2][2] != p.Cov[2][2] {
		t.Errorf("covariance %v against %v", r.Cov, p.Cov)
	}
	if s := root.Legs[0].Settings; s.GridScale != 0.9996 || s.Convergence != 0 {
		t.Errorf("settings %+v", s)
	}
}

func TestGridProblems(t *testing.T) {
	parseErr(t, "grid convergence\n", 1, 1, "takes convergence or scale")
	parseErr(t, "grid convergence x\n", 1, 18, "not a number")
	parseErr(t, "grid convergence 45\n", 1, 18, "not on any map projection")
	parseErr(t, "grid scale 1.5\n", 1, 12, "too far from 1")
	parseErr(t, "grid zone 30\n", 1, 6, "expected convergence or scale")
}
