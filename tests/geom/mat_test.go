package geom_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
)

func matNear(a, b geom.Mat3, tol float64) bool {
	for i := range 3 {
		for j := range 3 {
			if math.Abs(a[i][j]-b[i][j]) > tol {
				return false
			}
		}
	}
	return true
}

func TestMatrixArithmetic(t *testing.T) {
	a := geom.Mat3{{1, 2, 3}, {4, 5, 6}, {7, 8, 10}}
	if got := a.Add(geom.Identity()); got != (geom.Mat3{{2, 2, 3}, {4, 6, 6}, {7, 8, 11}}) {
		t.Errorf("Add = %v", got)
	}
	if got := a.Sub(a); got != (geom.Mat3{}) {
		t.Errorf("Sub = %v", got)
	}
	if got := a.Mul(geom.Identity()); got != a {
		t.Errorf("Mul by identity = %v", got)
	}
	if got := a.Transpose(); got[0][2] != 7 || got[2][0] != 3 {
		t.Errorf("Transpose = %v", got)
	}
	if got := a.Det(); math.Abs(got+3) > 1e-12 {
		t.Errorf("Det = %v", got)
	}
	if got := a.Apply(geom.Vec3{E: 1, N: 0, Z: -1}); got != (geom.Vec3{E: -2, N: -2, Z: -3}) {
		t.Errorf("Apply = %v", got)
	}
	if got := geom.Diagonal(1, 2, 3).Trace(); got != 6 {
		t.Errorf("Trace = %v", got)
	}
	if got := geom.Diagonal(1, 4, 9).Quadratic(geom.Vec3{E: 1, N: 1, Z: 1}); got != 14 {
		t.Errorf("Quadratic = %v", got)
	}
}

func TestInverse(t *testing.T) {
	a := geom.Mat3{{4, 1, 0.5}, {1, 3, 0.2}, {0.5, 0.2, 2}}
	inv, err := a.Inverse()
	if err != nil {
		t.Fatal(err)
	}
	if !matNear(a.Mul(inv), geom.Identity(), 1e-12) || !matNear(inv.Mul(a), geom.Identity(), 1e-12) {
		t.Errorf("a times its inverse is %v", a.Mul(inv))
	}
	tiny := geom.Diagonal(1e-6, 2e-6, 3e-6)
	if inv, err := tiny.Inverse(); err != nil || math.Abs(inv[2][2]-1/3e-6) > 1e-3 {
		t.Errorf("a small but sound matrix gave %v, %v", inv, err)
	}
}

func TestInverseSingular(t *testing.T) {
	for _, m := range []geom.Mat3{
		{},
		{{1, 2, 3}, {2, 4, 6}, {0, 0, 1}},
		{{1, 0, 0}, {0, 1, 0}, {0, 0, 1e-20}},
	} {
		if _, err := m.Inverse(); !errors.Is(err, geom.ErrSingular) {
			t.Errorf("%v gave %v", m, err)
		}
	}
}
