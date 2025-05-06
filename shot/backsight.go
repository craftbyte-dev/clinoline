package shot

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/clinoline/measure"
)

// BackOptions says how back readings were taken and how far they may
// disagree with the fore readings before the leg is reported.
type BackOptions struct {
	// CorrectedCompass is set when the back compass is a reversed
	// instrument, so its reading already points the way of the fore one.
	CorrectedCompass bool
	// CorrectedClino likewise for a back clinometer with its scale
	// reversed.
	CorrectedClino bool
	// CompassTolerance and ClinoTolerance are in degrees. Zero means the
	// default of 2.
	CompassTolerance float64
	ClinoTolerance   float64
}

// DefaultTolerance is the agreement, in degrees, a careful team expects
// between fore and back readings.
const DefaultTolerance = 2.0

// Backsight records how well the back readings of a leg agreed with the
// fore readings, as differences in degrees after the back readings are
// turned to point the same way.
type Backsight struct {
	CompassDiff float64
	ClinoDiff   float64
	// Compared is false for a part of the leg that had only one reading.
	CompassCompared bool
	ClinoCompared   bool
	// Exceeds is set when either difference is over its tolerance, or
	// when one end called the leg plumbed and the other did not.
	Exceeds bool
}

func (b Backsight) String() string {
	return fmt.Sprintf("compass %s clino %s", signed(b.CompassDiff), signed(b.ClinoDiff))
}

// signed writes a difference to a tenth with its sign, and a difference
// that rounds to nothing as +0.0 whichever side of zero it fell.
func signed(v float64) string {
	if math.Abs(v) < 0.05 {
		v = 0
	}
	return fmt.Sprintf("%+.1f", v)
}

// Merge combines a fore reading with a back reading of the same leg and
// returns the averaged reading. The tape is taken from the fore reading.
// A bearing is averaged on the circle, so 359 and a back of 181 give 0
// rather than 180.
func Merge(fore Reading, back Reading, opt BackOptions) (Reading, Backsight) {
	ctol, ktol := opt.CompassTolerance, opt.ClinoTolerance
	if ctol <= 0 {
		ctol = DefaultTolerance
	}
	if ktol <= 0 {
		ktol = DefaultTolerance
	}
	out := fore
	var b Backsight

	backClino := back.Clino
	if !opt.CorrectedClino {
		backClino = backClino.Reverse()
	}
	switch {
	case fore.Clino.Plumb != measure.NotPlumb || backClino.Plumb != measure.NotPlumb:
		b.ClinoCompared = true
		if fore.Clino.Plumb != backClino.Plumb {
			b.Exceeds = true
			b.ClinoDiff = backClino.Degrees - fore.Clino.Degrees
		}
	default:
		b.ClinoCompared = true
		b.ClinoDiff = backClino.Degrees - fore.Clino.Degrees
		out.Clino = measure.Clino{Degrees: fore.Clino.Degrees + b.ClinoDiff/2}
		if math.Abs(b.ClinoDiff) > ktol {
			b.Exceeds = true
		}
	}

	switch {
	case fore.HasCompass && back.HasCompass:
		bc := back.Compass
		if !opt.CorrectedCompass {
			bc += 180
		}
		b.CompassCompared = true
		b.CompassDiff = measure.Difference(fore.Compass, bc)
		out.Compass = measure.Normalise(fore.Compass + b.CompassDiff/2)
		if math.Abs(b.CompassDiff) > ctol && !out.Clino.IsVertical() {
			b.Exceeds = true
		}
	case back.HasCompass:
		out.HasCompass = true
		out.Compass = back.Compass
		if !opt.CorrectedCompass {
			out.Compass = measure.Normalise(back.Compass + 180)
		}
	}
	return out, b
}
