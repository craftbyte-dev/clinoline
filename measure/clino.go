package measure

import (
	"errors"
	"fmt"
	"strings"
)

// Plumb marks a leg taken straight up or down a pitch, where the compass
// means nothing and is not read.
type Plumb int

const (
	// NotPlumb is an ordinary leg with a clinometer angle.
	NotPlumb Plumb = iota
	// PlumbUp is a vertical leg climbing.
	PlumbUp
	// PlumbDown is a vertical leg descending.
	PlumbDown
)

func (p Plumb) String() string {
	switch p {
	case PlumbUp:
		return "up"
	case PlumbDown:
		return "down"
	default:
		return "inclined"
	}
}

// Clino is one clinometer reading.
type Clino struct {
	// Degrees above the horizontal, negative below. It is 90 or -90 for a
	// plumbed leg.
	Degrees float64
	// Plumb is set when the book said UP or DOWN rather than an angle.
	Plumb Plumb
}

// IsVertical reports whether the leg runs straight up or down, either by
// being plumbed or by reading a full 90.
func (c Clino) IsVertical() bool {
	return c.Plumb != NotPlumb || c.Degrees == 90 || c.Degrees == -90
}

// ParseClino reads a clinometer reading. UP and DOWN (or U and D) mark a
// plumbed leg, LEVEL (or H) a level one. A number is taken in the given
// unit and must lie between -90 and 90 degrees once converted.
func ParseClino(text string, unit AngleUnit) (Clino, error) {
	s := strings.ToUpper(strings.TrimSpace(text))
	switch s {
	case "":
		return Clino{}, errEmpty
	case "UP", "U":
		return Clino{Degrees: 90, Plumb: PlumbUp}, nil
	case "DOWN", "D":
		return Clino{Degrees: -90, Plumb: PlumbDown}, nil
	case "LEVEL", "H":
		return Clino{}, nil
	}
	if unit == Mils {
		return Clino{}, errors.New("a clinometer is not read in mils here")
	}
	v, err := number(s)
	if err != nil {
		return Clino{}, fmt.Errorf("clino %q: %w", text, err)
	}
	d := unit.Degrees(v)
	if d < -90 || d > 90 {
		return Clino{}, fmt.Errorf("clino %q is steeper than vertical", text)
	}
	return Clino{Degrees: d}, nil
}

// Reverse is the reading the same leg gives when taken from the other end.
func (c Clino) Reverse() Clino {
	switch c.Plumb {
	case PlumbUp:
		return Clino{Degrees: -90, Plumb: PlumbDown}
	case PlumbDown:
		return Clino{Degrees: 90, Plumb: PlumbUp}
	}
	return Clino{Degrees: -c.Degrees}
}

func (c Clino) String() string {
	switch c.Plumb {
	case PlumbUp:
		return "UP"
	case PlumbDown:
		return "DOWN"
	}
	return fmt.Sprintf("%+.1f", c.Degrees)
}
