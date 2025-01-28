package measure

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// AngleUnit is the graduation of a compass or a clinometer.
type AngleUnit int

const (
	// Degrees is the default for both instruments.
	Degrees AngleUnit = iota
	// Grads divide a circle into 400, as some European compasses do.
	Grads
	// Mils divide a circle into 6400, the military convention.
	Mils
	// Percent is a clinometer graduated in grade, rise over run times 100.
	// It is meaningless for a compass.
	Percent
)

// Degrees converts a reading in this unit to degrees. Percent is a slope,
// not an angle, so it converts through the arctangent.
func (u AngleUnit) Degrees(v float64) float64 {
	switch u {
	case Grads:
		return v * 0.9
	case Mils:
		return v * 360 / 6400
	case Percent:
		return math.Atan(v/100) * 180 / math.Pi
	default:
		return v
	}
}

// From converts degrees back into this unit.
func (u AngleUnit) From(d float64) float64 {
	switch u {
	case Grads:
		return d / 0.9
	case Mils:
		return d * 6400 / 360
	case Percent:
		return math.Tan(d*math.Pi/180) * 100
	default:
		return d
	}
}

func (u AngleUnit) String() string {
	switch u {
	case Grads:
		return "grads"
	case Mils:
		return "mils"
	case Percent:
		return "percent"
	default:
		return "degrees"
	}
}

// ParseAngleUnit reads an angle unit name as written in a units directive.
func ParseAngleUnit(name string) (AngleUnit, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "deg", "degree", "degrees":
		return Degrees, nil
	case "grad", "grads", "gon", "gons":
		return Grads, nil
	case "mil", "mils":
		return Mils, nil
	case "percent", "%", "grade":
		return Percent, nil
	}
	return Degrees, fmt.Errorf("unknown angle unit %q", name)
}

// ParseBearing reads a compass reading and returns degrees from north,
// clockwise, in [0, 360). It takes a number in the given unit, degrees
// and minutes as "41:30", or a quadrant bearing such as "N41.5E" or
// "S10W", which is always in degrees.
func ParseBearing(text string, unit AngleUnit) (float64, error) {
	s := strings.ToUpper(strings.TrimSpace(text))
	if s == "" {
		return 0, errEmpty
	}
	if unit == Percent {
		return 0, errors.New("a compass cannot be read in percent")
	}
	var d float64
	var err error
	switch {
	case s[0] == 'N' || s[0] == 'S':
		d, err = quadrant(s)
	case strings.Contains(s, ":"):
		d, err = degreesMinutes(s)
	default:
		var v float64
		v, err = number(s)
		if err == nil && v < 0 {
			err = errors.New("a bearing cannot be negative")
		}
		d = unit.Degrees(v)
	}
	if err != nil {
		return 0, fmt.Errorf("bearing %q: %w", text, err)
	}
	if d > 360 {
		return 0, fmt.Errorf("bearing %q is more than a full circle", text)
	}
	return Normalise(d), nil
}

func quadrant(s string) (float64, error) {
	if len(s) < 3 {
		return 0, errors.New("a quadrant bearing needs an angle between the letters")
	}
	from, to := s[0], s[len(s)-1]
	if to != 'E' && to != 'W' {
		return 0, errors.New("a quadrant bearing ends in E or W")
	}
	a, err := number(s[1 : len(s)-1])
	if err != nil {
		return 0, err
	}
	if a < 0 || a > 90 {
		return 0, errors.New("a quadrant angle lies between 0 and 90")
	}
	switch {
	case from == 'N' && to == 'E':
		return a, nil
	case from == 'S' && to == 'E':
		return 180 - a, nil
	case from == 'S' && to == 'W':
		return 180 + a, nil
	default:
		return 360 - a, nil
	}
}

func degreesMinutes(s string) (float64, error) {
	deg, min, _ := strings.Cut(s, ":")
	d, err := number(deg)
	if err != nil {
		return 0, err
	}
	m, err := number(min)
	if err != nil {
		return 0, err
	}
	if d < 0 || d != math.Trunc(d) {
		return 0, errors.New("degrees must be whole when minutes follow")
	}
	if m < 0 || m >= 60 {
		return 0, errors.New("minutes lie between 0 and 60")
	}
	return d + m/60, nil
}

// Normalise brings any angle into [0, 360).
func Normalise(d float64) float64 {
	d = math.Mod(d, 360)
	if d < 0 {
		d += 360
	}
	if d >= 360 {
		d = 0
	}
	return d
}

// Difference is the signed smallest turn from a to b, in (-180, 180].
func Difference(a, b float64) float64 {
	d := math.Mod(b-a, 360)
	switch {
	case d > 180:
		d -= 360
	case d <= -180:
		d += 360
	}
	return d
}
