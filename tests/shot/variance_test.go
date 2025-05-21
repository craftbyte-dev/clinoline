package shot_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

func TestSDDefaults(t *testing.T) {
	got := shot.SD{Compass: 0.5}.WithDefaults()
	if got.Tape != shot.DefaultSD.Tape || got.Compass != 0.5 || got.Clino != shot.DefaultSD.Clino {
		t.Errorf("got %+v", got)
	}
}

func TestCovarianceOfALevelLegNorth(t *testing.T) {
	sd := shot.SD{Tape: 0.1, Compass: 1, Clino: 2}
	c := shot.Covariance(reading(10, 0, 0), 0, sd, shot.Backsight{})
	rad := math.Pi / 180
	// along the leg only the tape matters, across it the compass, and up
	// and down the clino
	want := [3]float64{(10 * rad) * (10 * rad), 0.01, (20 * rad) * (20 * rad)}
	for i, w := range want {
		if math.Abs(c[i][i]-w) > 2e-6 {
			t.Errorf("variance %d is %v, want %v", i, c[i][i], w)
		}
	}
	if math.Abs(c[0][1]) > 1e-12 || math.Abs(c[0][2]) > 1e-12 || math.Abs(c[1][2]) > 1e-12 {
		t.Errorf("a leg along an axis has cross terms: %v", c)
	}
}

func TestCovarianceIsSymmetricAndTurnsWithTheLeg(t *testing.T) {
	sd := shot.SD{}
	for _, b := range []float64{0, 30, 135, 250} {
		for _, k := range []float64{-60, -10, 0, 25, 80} {
			c := shot.Covariance(reading(8, b, k), b, sd, shot.Backsight{})
			for i := range 3 {
				for j := range 3 {
					if math.Abs(c[i][j]-c[j][i]) > 1e-15 {
						t.Errorf("not symmetric at %v %v", b, k)
					}
				}
			}
			if _, err := c.Inverse(); err != nil {
				t.Errorf("bearing %v clino %v: %v", b, k, err)
			}
			// the trace does not depend on which way the leg points
			flat := shot.Covariance(reading(8, 0, k), 0, sd, shot.Backsight{})
			if math.Abs(c.Trace()-flat.Trace()) > 1e-12 {
				t.Errorf("trace changed with bearing: %v against %v", c.Trace(), flat.Trace())
			}
		}
	}
}

func TestCovarianceAveragedHalvesAngles(t *testing.T) {
	sd := shot.SD{Tape: 1e-9, Compass: 2, Clino: 2}
	both := shot.Backsight{CompassCompared: true, ClinoCompared: true}
	one := shot.Covariance(reading(10, 0, 0), 0, sd, shot.Backsight{})
	two := shot.Covariance(reading(10, 0, 0), 0, sd, both)
	if math.Abs(two[0][0]-one[0][0]/2) > 1e-6 || math.Abs(two[2][2]-one[2][2]/2) > 1e-6 {
		t.Errorf("one %v, averaged %v", one, two)
	}
}

func TestCovariancePlumbed(t *testing.T) {
	up := shot.Reading{Tape: 10, Clino: measure.Clino{Degrees: 90, Plumb: measure.PlumbUp}}
	c := shot.Covariance(up, 0, shot.SD{Tape: 0.1, Clino: 1}, shot.Backsight{})
	side := 10 * math.Pi / 180
	if math.Abs(c[2][2]-0.01) > 2e-6 || math.Abs(c[0][0]-side*side) > 2e-6 || c[0][0] != c[1][1] {
		t.Errorf("plumbed covariance %v", c)
	}
	none := shot.Reading{Tape: 0, Clino: measure.Clino{Degrees: -90}}
	if _, err := shot.Covariance(none, 0, shot.SD{}, shot.Backsight{}).Inverse(); err != nil {
		t.Errorf("a zero length vertical leg is singular: %v", err)
	}
	zero := shot.Covariance(reading(0, 45, 10), 45, shot.SD{}, shot.Backsight{})
	if _, err := zero.Inverse(); err != nil {
		t.Errorf("a zero length leg is singular: %v", err)
	}
}

func TestCovarianceHalvesOnlyTheAnglesCompared(t *testing.T) {
	sd := shot.SD{Tape: 1e-9, Compass: 2, Clino: 2}
	one := shot.Covariance(reading(10, 0, 0), 0, sd, shot.Backsight{})
	clino := shot.Covariance(reading(10, 0, 0), 0, sd, shot.Backsight{ClinoCompared: true})
	// a leg north: east is held by the compass, up by the clino
	if math.Abs(clino[0][0]-one[0][0]) > 1e-12 || math.Abs(clino[2][2]-one[2][2]/2) > 1e-6 {
		t.Errorf("one %v, clino backsight %v", one, clino)
	}
	compass := shot.Covariance(reading(10, 0, 0), 0, sd, shot.Backsight{CompassCompared: true})
	if math.Abs(compass[0][0]-one[0][0]/2) > 1e-6 || math.Abs(compass[2][2]-one[2][2]) > 1e-12 {
		t.Errorf("one %v, compass backsight %v", one, compass)
	}
}
