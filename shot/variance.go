package shot

import (
	"math"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
)

// SD is the standard deviation of each reading: the tape and a diver's
// depth gauge in metres and the two angles in degrees. Zero in any field
// means the default.
type SD struct {
	Tape, Compass, Clino, Depth float64
}

// DefaultSD is what a careful team with a fibreglass tape and sighting
// instruments achieves underground, and a diver with a digital gauge.
var DefaultSD = SD{Tape: 0.05, Compass: 1.5, Clino: 1.5, Depth: 0.1}

// WithDefaults fills any unset field from DefaultSD.
func (s SD) WithDefaults() SD {
	if s.Tape <= 0 {
		s.Tape = DefaultSD.Tape
	}
	if s.Compass <= 0 {
		s.Compass = DefaultSD.Compass
	}
	if s.Clino <= 0 {
		s.Clino = DefaultSD.Clino
	}
	if s.Depth <= 0 {
		s.Depth = DefaultSD.Depth
	}
	return s
}

// floor keeps every covariance invertible, even for a leg of no length,
// at a millimetre standard deviation.
const floor = 1e-6

// Covariance is the 3 by 3 covariance of the leg's displacement, found by
// carrying the reading errors through the reduction to first order. The
// bearing must already be the one Vector used. An angle that was the mean
// of a fore and a back reading, as the backsight records, has half the
// variance of one reading, and each angle is judged on its own: a back
// clino with no back compass tightens only the clino.
func Covariance(r Reading, bearing float64, sd SD, backs Backsight) geom.Mat3 {
	sd = sd.WithDefaults()
	sL := sd.Tape
	sb := sd.Compass * math.Pi / 180
	sc := sd.Clino * math.Pi / 180
	if backs.CompassCompared {
		sb /= math.Sqrt2
	}
	if backs.ClinoCompared {
		sc /= math.Sqrt2
	}
	L := r.Tape
	if r.Clino.Plumb != measure.NotPlumb || !r.HasCompass {
		// a plumbed leg can only wander sideways by the clino error
		h := L * sc
		return geom.Diagonal(h*h+floor, h*h+floor, sL*sL+floor)
	}
	b := bearing * math.Pi / 180
	c := r.Clino.Degrees * math.Pi / 180
	sinB, cosB := math.Sin(b), math.Cos(b)
	sinC, cosC := math.Sin(c), math.Cos(c)
	// columns are the derivatives by tape, bearing and clino
	j := geom.Mat3{
		{cosC * sinB, L * cosC * cosB, -L * sinC * sinB},
		{cosC * cosB, -L * cosC * sinB, -L * sinC * cosB},
		{sinC, 0, L * cosC},
	}
	cov := j.Mul(geom.Diagonal(sL*sL, sb*sb, sc*sc)).Mul(j.Transpose())
	return cov.Add(geom.Diagonal(floor, floor, floor))
}
