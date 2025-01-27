// Package measure reads the numbers a cave surveyor writes in a book:
// tape lengths, compass bearings and clinometer readings, in whichever
// units the instruments were marked in.
package measure

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// LengthUnit is the unit a tape or a depth gauge is read in.
type LengthUnit int

const (
	// Metres is the default for every length.
	Metres LengthUnit = iota
	// Feet is common on older British and American surveys.
	Feet
	// Yards turns up on very old surveys copied from paper.
	Yards
)

const (
	metresPerFoot = 0.3048
	metresPerInch = 0.0254
)

// MaxLength is the longest single reading accepted, in metres. No tape or
// laser used underground reaches it, so anything longer is a typing slip.
const MaxLength = 1000.0

var errEmpty = errors.New("empty reading")

// Metres converts a reading in this unit to metres.
func (u LengthUnit) Metres(v float64) float64 {
	switch u {
	case Feet:
		return v * metresPerFoot
	case Yards:
		return v * 3 * metresPerFoot
	default:
		return v
	}
}

// From converts metres back into this unit.
func (u LengthUnit) From(m float64) float64 {
	switch u {
	case Feet:
		return m / metresPerFoot
	case Yards:
		return m / (3 * metresPerFoot)
	default:
		return m
	}
}

func (u LengthUnit) String() string {
	switch u {
	case Feet:
		return "feet"
	case Yards:
		return "yards"
	default:
		return "metres"
	}
}

// ParseLengthUnit reads a unit name as written in a units directive.
func ParseLengthUnit(name string) (LengthUnit, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "m", "metre", "metres", "meter", "meters":
		return Metres, nil
	case "ft", "foot", "feet":
		return Feet, nil
	case "yd", "yard", "yards":
		return Yards, nil
	}
	return Metres, fmt.Errorf("unknown length unit %q", name)
}

// ParseLength reads one length and returns it in metres. A bare number is
// taken in the given unit. A suffix overrides it: "12.4m", "40ft", and the
// feet and inches forms "12'6" and 12'6" that old books use.
func ParseLength(text string, unit LengthUnit) (float64, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return 0, errEmpty
	}
	var m float64
	var err error
	switch {
	case strings.Contains(s, "'"):
		m, err = feetAndInches(s)
	case strings.HasSuffix(s, "ft"):
		m, err = number(strings.TrimSuffix(s, "ft"))
		m *= metresPerFoot
	case strings.HasSuffix(s, "m"):
		m, err = number(strings.TrimSuffix(s, "m"))
	default:
		m, err = number(s)
		m = unit.Metres(m)
	}
	if err != nil {
		return 0, fmt.Errorf("length %q: %w", text, err)
	}
	if m < 0 {
		return 0, fmt.Errorf("length %q is negative", text)
	}
	if m > MaxLength {
		return 0, fmt.Errorf("length %q is longer than %g m", text, MaxLength)
	}
	return m, nil
}

func feetAndInches(s string) (float64, error) {
	feet, inches, _ := strings.Cut(s, "'")
	f, err := number(feet)
	if err != nil {
		return 0, err
	}
	inches = strings.TrimSuffix(strings.TrimSpace(inches), "\"")
	if inches == "" {
		return f * metresPerFoot, nil
	}
	in, err := number(inches)
	if err != nil {
		return 0, err
	}
	if in >= 12 {
		return 0, fmt.Errorf("%g inches is a foot or more", in)
	}
	if f != math.Trunc(f) {
		return 0, errors.New("feet must be whole when inches follow")
	}
	return f*metresPerFoot + in*metresPerInch, nil
}

// number reads a plain decimal. Exponents, hex, infinities and the other
// forms strconv accepts are refused, since none of them belongs in a book.
func number(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errEmpty
	}
	digits := 0
	for i, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '.':
		case (r == '-' || r == '+') && i == 0:
		default:
			return 0, fmt.Errorf("unexpected %q", r)
		}
	}
	if digits == 0 || strings.Count(s, ".") > 1 {
		return 0, errors.New("not a number")
	}
	return strconv.ParseFloat(s, 64)
}

// FormatLength writes metres in the given unit to a fixed number of places.
func FormatLength(m float64, unit LengthUnit, places int) string {
	return strconv.FormatFloat(unit.From(m), 'f', places, 64)
}
