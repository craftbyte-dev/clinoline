// Package adjust closes the loops of a survey network by least squares,
// so every station gets one position that the legs agree on as well as
// their errors allow.
package adjust

import (
	"errors"
	"math"
)

// ErrNotPositive is returned when the normal equations are not positive
// definite, which means part of the network is not tied to anything.
var ErrNotPositive = errors.New("the network cannot be solved: part of it is not tied down")

// sym is a dense symmetric matrix stored as full rows.
type sym struct {
	n int
	a []float64
}

func newSym(n int) *sym { return &sym{n: n, a: make([]float64, n*n)} }

func (m *sym) at(i, j int) float64     { return m.a[i*m.n+j] }
func (m *sym) add(i, j int, v float64) { m.a[i*m.n+j] += v }

// chol is the lower triangle L of a factored matrix, m = L L'.
type chol struct {
	n int
	l []float64
}

// factor takes the Cholesky factor of m. It refuses a pivot that is not
// clearly positive next to the largest diagonal entry.
func factor(m *sym) (*chol, error) {
	n := m.n
	l := make([]float64, n*n)
	biggest := 0.0
	for i := range n {
		biggest = math.Max(biggest, math.Abs(m.at(i, i)))
	}
	for j := range n {
		s := m.at(j, j)
		for k := range j {
			s -= l[j*n+k] * l[j*n+k]
		}
		if !(s > 1e-13*biggest) {
			return nil, ErrNotPositive
		}
		d := math.Sqrt(s)
		l[j*n+j] = d
		for i := j + 1; i < n; i++ {
			s := m.at(i, j)
			for k := range j {
				s -= l[i*n+k] * l[j*n+k]
			}
			l[i*n+j] = s / d
		}
	}
	return &chol{n: n, l: l}, nil
}

// solve returns x with m x = b, by a forward then a backward substitution.
func (c *chol) solve(b []float64) []float64 {
	n, l := c.n, c.l
	y := make([]float64, n)
	for i := range n {
		s := b[i]
		for k := range i {
			s -= l[i*n+k] * y[k]
		}
		y[i] = s / l[i*n+i]
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := y[i]
		for k := i + 1; k < n; k++ {
			s -= l[k*n+i] * x[k]
		}
		x[i] = s / l[i*n+i]
	}
	return x
}
