package shot

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/clinoline/measure"
)

// Quantity names something read on a leg that can carry a calibration.
type Quantity int

const (
	Tape Quantity = iota
	Compass
	Clino
	BackCompass
	BackClino
	Depth
	Counter
	quantities
)

var quantityNames = [...]string{"tape", "compass", "clino", "backcompass", "backclino", "depth", "counter"}

func (q Quantity) String() string {
	if q < 0 || q >= quantities {
		return fmt.Sprintf("quantity(%d)", int(q))
	}
	return quantityNames[q]
}

// ParseQuantity reads a quantity name as written in a calibrate directive.
func ParseQuantity(name string) (Quantity, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "length":
		return Tape, nil
	case "bearing":
		return Compass, nil
	case "gradient":
		return Clino, nil
	}
	for i, s := range quantityNames {
		if s == n {
			return Quantity(i), nil
		}
	}
	return 0, fmt.Errorf("unknown quantity %q", name)
}

// Calibration is what must be done to a raw reading to correct it: the
// zero error is taken off first, then the remainder is multiplied by the
// scale. The zero is in the units the reading was converted to, metres or
// degrees. A zero Scale means 1, so the zero value is no correction.
type Calibration struct {
	Zero  float64
	Scale float64
}

// Apply corrects one reading.
func (c Calibration) Apply(v float64) float64 {
	s := c.Scale
	if s == 0 {
		s = 1
	}
	return (v - c.Zero) * s
}

// IsIdentity reports whether the calibration changes nothing.
func (c Calibration) IsIdentity() bool {
	return c.Zero == 0 && (c.Scale == 0 || c.Scale == 1)
}

// Calibrations holds one calibration for every quantity.
type Calibrations [quantities]Calibration

// Correct applies the tape, compass and clino calibrations to a fore
// reading. Plumbed legs keep their clino, since UP and DOWN were not read
// off a scale.
func (cs *Calibrations) Correct(r Reading) Reading {
	return cs.correct(r, Compass, Clino)
}

// CorrectBack applies the back instrument calibrations instead.
func (cs *Calibrations) CorrectBack(r Reading) Reading {
	return cs.correct(r, BackCompass, BackClino)
}

func (cs *Calibrations) correct(r Reading, compass, clino Quantity) Reading {
	out := r
	out.Tape = cs[Tape].Apply(r.Tape)
	if out.Tape < 0 {
		out.Tape = 0
	}
	if r.HasCompass {
		out.Compass = measure.Normalise(cs[compass].Apply(r.Compass))
	}
	if r.Clino.Plumb == measure.NotPlumb {
		d := cs[clino].Apply(r.Clino.Degrees)
		d = max(-90, min(90, d))
		out.Clino = measure.Clino{Degrees: d}
	}
	return out
}
