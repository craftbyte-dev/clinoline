package geom

import (
	"errors"
	"math"
)

// Mat3 is a 3 by 3 matrix, rows then columns, in the same east, north and
// up order as Vec3. Leg covariances are symmetric ones.
type Mat3 [3][3]float64

// Identity is the unit matrix.
func Identity() Mat3 { return Mat3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}} }

// Diagonal builds a matrix with only a diagonal.
func Diagonal(e, n, z float64) Mat3 { return Mat3{{e, 0, 0}, {0, n, 0}, {0, 0, z}} }

// Add returns m + o.
func (m Mat3) Add(o Mat3) Mat3 {
	var r Mat3
	for i := range 3 {
		for j := range 3 {
			r[i][j] = m[i][j] + o[i][j]
		}
	}
	return r
}

// Sub returns m - o.
func (m Mat3) Sub(o Mat3) Mat3 { return m.Add(o.Scale(-1)) }

// Scale returns m times k.
func (m Mat3) Scale(k float64) Mat3 {
	var r Mat3
	for i := range 3 {
		for j := range 3 {
			r[i][j] = m[i][j] * k
		}
	}
	return r
}

// Mul returns the product m o.
func (m Mat3) Mul(o Mat3) Mat3 {
	var r Mat3
	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				r[i][j] += m[i][k] * o[k][j]
			}
		}
	}
	return r
}

// Apply returns m v.
func (m Mat3) Apply(v Vec3) Vec3 {
	return Vec3{
		E: m[0][0]*v.E + m[0][1]*v.N + m[0][2]*v.Z,
		N: m[1][0]*v.E + m[1][1]*v.N + m[1][2]*v.Z,
		Z: m[2][0]*v.E + m[2][1]*v.N + m[2][2]*v.Z,
	}
}

// Transpose swaps rows and columns.
func (m Mat3) Transpose() Mat3 {
	var r Mat3
	for i := range 3 {
		for j := range 3 {
			r[i][j] = m[j][i]
		}
	}
	return r
}

// Det is the determinant.
func (m Mat3) Det() float64 {
	return m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
}

// Trace is the sum of the diagonal, which for a covariance is the total
// variance.
func (m Mat3) Trace() float64 { return m[0][0] + m[1][1] + m[2][2] }

// ErrSingular is returned when a matrix has no inverse.
var ErrSingular = errors.New("the matrix is singular")

// Inverse returns the inverse by the adjugate. A determinant that is tiny
// next to the size of the entries counts as singular.
func (m Mat3) Inverse() (Mat3, error) {
	d := m.Det()
	scale := 0.0
	for i := range 3 {
		for j := range 3 {
			scale = math.Max(scale, math.Abs(m[i][j]))
		}
	}
	if scale == 0 || math.Abs(d) <= 1e-12*scale*scale*scale {
		return Mat3{}, ErrSingular
	}
	var c Mat3
	for i := range 3 {
		for j := range 3 {
			a, b := (i+1)%3, (i+2)%3
			p, q := (j+1)%3, (j+2)%3
			c[j][i] = (m[a][p]*m[b][q] - m[a][q]*m[b][p]) / d
		}
	}
	return c, nil
}

// Quadratic is v' m v, the squared length of v measured by m.
func (m Mat3) Quadratic(v Vec3) float64 { return v.Dot(m.Apply(v)) }
