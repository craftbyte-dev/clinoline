package svy

import (
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

// change gives the current scope its own copy of the settings, lets fn
// alter it, and keeps the result for the legs that follow. Legs already
// read hold the old copy and are not affected.
func (p *parser) change(fn func(*Settings)) {
	sc := p.top()
	next := *sc.settings
	fn(&next)
	sc.settings = &next
}

func (p *parser) units(l Line) error {
	t := l.Tokens
	if len(t) < 3 {
		return errorf(l.Pos(), "units takes one or more quantities and a unit")
	}
	unit := t[len(t)-1]
	var qs []shot.Quantity
	for _, tok := range t[1 : len(t)-1] {
		q, err := shot.ParseQuantity(tok.Text)
		if err != nil {
			return errorf(tok.Pos, "%v", err)
		}
		qs = append(qs, q)
	}
	var lengths, angles bool
	for _, q := range qs {
		switch q {
		case shot.Tape, shot.Depth, shot.Counter:
			lengths = true
		default:
			angles = true
		}
	}
	if lengths && angles {
		return errorf(t[1].Pos, "lengths and angles cannot share a unit")
	}
	if lengths {
		u, err := measure.ParseLengthUnit(unit.Text)
		if err != nil {
			return errorf(unit.Pos, "%v", err)
		}
		p.change(func(s *Settings) {
			for _, q := range qs {
				switch q {
				case shot.Tape:
					s.Units.Tape = u
				case shot.Depth:
					s.Units.Depth = u
				default:
					s.Units.Counter = u
				}
			}
		})
		return nil
	}
	u, err := measure.ParseAngleUnit(unit.Text)
	if err != nil {
		return errorf(unit.Pos, "%v", err)
	}
	for i, q := range qs {
		if u == measure.Percent && (q == shot.Compass || q == shot.BackCompass) {
			return errorf(t[1+i].Pos, "a compass cannot be read in percent")
		}
		if u == measure.Mils && (q == shot.Clino || q == shot.BackClino) {
			return errorf(t[1+i].Pos, "a clinometer is not read in mils here")
		}
	}
	p.change(func(s *Settings) {
		for _, q := range qs {
			switch q {
			case shot.Compass:
				s.Units.Compass, s.Units.BackCompass = u, u
			case shot.BackCompass:
				s.Units.BackCompass = u
			case shot.Clino:
				s.Units.Clino, s.Units.BackClino = u, u
			default:
				s.Units.BackClino = u
			}
		}
	})
	return nil
}

// calibrate reads "calibrate compass zero 1.5 scale 1.0". The zero is in
// the units currently set for the quantity and is stored converted.
func (p *parser) calibrate(l Line) error {
	t := l.Tokens
	if len(t) != 4 && len(t) != 6 {
		return errorf(l.Pos(), "calibrate takes a quantity then zero, scale or both, each with a value")
	}
	q, err := shot.ParseQuantity(t[1].Text)
	if err != nil {
		return errorf(t[1].Pos, "%v", err)
	}
	cur := p.top().settings
	c := shot.Calibration{Scale: 1}
	seen := map[string]bool{}
	for i := 2; i < len(t); i += 2 {
		key, val := strings.ToLower(t[i].Text), t[i+1]
		if seen[key] {
			return errorf(t[i].Pos, "%s is given twice", key)
		}
		seen[key] = true
		v, err := strconv.ParseFloat(val.Text, 64)
		if err != nil || v != v || v > 1e6 || v < -1e6 {
			return errorf(val.Pos, "%q is not a number", val.Text)
		}
		switch key {
		case "zero":
			c.Zero = convertZero(q, v, cur.Units)
		case "scale":
			if v <= 0.5 || v >= 2 {
				return errorf(val.Pos, "a scale of %g is not a calibration", v)
			}
			c.Scale = v
		default:
			return errorf(t[i].Pos, "expected zero or scale, found %q", t[i].Text)
		}
	}
	p.change(func(s *Settings) { s.Cal[q] = c })
	return nil
}

func convertZero(q shot.Quantity, v float64, u Units) float64 {
	switch q {
	case shot.Tape:
		return u.Tape.Metres(v)
	case shot.Depth:
		return u.Depth.Metres(v)
	case shot.Counter:
		return u.Counter.Metres(v)
	case shot.Compass:
		return u.Compass.Degrees(v)
	case shot.BackCompass:
		return u.BackCompass.Degrees(v)
	case shot.Clino:
		return u.Clino.Degrees(v)
	default:
		return u.BackClino.Degrees(v)
	}
}

// declination reads the angle from magnetic to true north, east positive,
// in degrees whatever the compass is graduated in, or "auto" to look it
// up in the magnetic table by the survey date.
func (p *parser) declination(l Line) error {
	t := l.Tokens
	if len(t) != 2 {
		return errorf(l.Pos(), "declination takes one angle in degrees, east positive, or auto")
	}
	if t[1].Text == "auto" {
		p.change(func(s *Settings) { s.AutoDeclination = true })
		return nil
	}
	v, err := strconv.ParseFloat(t[1].Text, 64)
	if err != nil || !(v >= -90 && v <= 90) {
		return errorf(t[1].Pos, "%q is not a declination between -90 and 90", t[1].Text)
	}
	p.change(func(s *Settings) { s.Declination, s.AutoDeclination = v, false })
	return nil
}

// backs reads "backs corrected compass clino" or "backs plain".
func (p *parser) backs(l Line) error {
	t := l.Tokens
	if len(t) < 2 {
		return errorf(l.Pos(), "backs takes corrected or plain, then the instruments")
	}
	var corrected bool
	switch strings.ToLower(t[1].Text) {
	case "corrected":
		corrected = true
	case "plain":
	default:
		return errorf(t[1].Pos, "expected corrected or plain, found %q", t[1].Text)
	}
	compass, clino := len(t) == 2, len(t) == 2
	for _, tok := range t[2:] {
		switch strings.ToLower(tok.Text) {
		case "compass":
			compass = true
		case "clino":
			clino = true
		default:
			return errorf(tok.Pos, "expected compass or clino, found %q", tok.Text)
		}
	}
	p.change(func(s *Settings) {
		if compass {
			s.Back.CorrectedCompass = corrected
		}
		if clino {
			s.Back.CorrectedClino = corrected
		}
	})
	return nil
}

// tolerance reads "tolerance compass 2 clino 1.5".
func (p *parser) tolerance(l Line) error {
	t := l.Tokens
	if len(t) != 3 && len(t) != 5 {
		return errorf(l.Pos(), "tolerance takes compass, clino or both, each with degrees")
	}
	var compass, clino float64
	for i := 1; i < len(t); i += 2 {
		v, err := strconv.ParseFloat(t[i+1].Text, 64)
		if err != nil || !(v > 0 && v <= 45) {
			return errorf(t[i+1].Pos, "%q is not a tolerance between 0 and 45 degrees", t[i+1].Text)
		}
		switch strings.ToLower(t[i].Text) {
		case "compass":
			compass = v
		case "clino":
			clino = v
		default:
			return errorf(t[i].Pos, "expected compass or clino, found %q", t[i].Text)
		}
	}
	p.change(func(s *Settings) {
		if compass > 0 {
			s.Back.CompassTolerance = compass
		}
		if clino > 0 {
			s.Back.ClinoTolerance = clino
		}
	})
	return nil
}

// sd reads "sd tape 0.02 compass 1 clino 1", in metres for the tape and
// degrees for the angles whatever units the readings are in. Any subset
// may be given, in any order.
func (p *parser) sd(l Line) error {
	t := l.Tokens
	if len(t) < 3 || len(t)%2 == 0 {
		return errorf(l.Pos(), "sd takes tape, compass, clino or depth, each with a standard deviation")
	}
	next := p.top().settings.SD
	seen := map[string]bool{}
	for i := 1; i < len(t); i += 2 {
		key := strings.ToLower(t[i].Text)
		if seen[key] {
			return errorf(t[i].Pos, "%s is given twice", key)
		}
		seen[key] = true
		v, err := strconv.ParseFloat(t[i+1].Text, 64)
		if err != nil || !(v > 0 && v <= 100) {
			return errorf(t[i+1].Pos, "%q is not a standard deviation", t[i+1].Text)
		}
		switch key {
		case "tape":
			next.Tape = v
		case "compass":
			next.Compass = v
		case "clino":
			next.Clino = v
		case "depth":
			next.Depth = v
		default:
			return errorf(t[i].Pos, "expected tape, compass, clino or depth, found %q", t[i].Text)
		}
	}
	p.change(func(s *Settings) { s.SD = next })
	return nil
}

// grid reads "grid convergence -0.85" or "grid scale 0.99962", for a
// survey whose fixes are in a map projection rather than true north.
func (p *parser) grid(l Line) error {
	t := l.Tokens
	if len(t) != 3 {
		return errorf(l.Pos(), "grid takes convergence or scale, then its value")
	}
	v, err := strconv.ParseFloat(t[2].Text, 64)
	if err != nil {
		return errorf(t[2].Pos, "%q is not a number", t[2].Text)
	}
	switch strings.ToLower(t[1].Text) {
	case "convergence":
		if !(v >= -10 && v <= 10) {
			return errorf(t[2].Pos, "a convergence of %s is not on any map projection in use", t[2].Text)
		}
		p.change(func(s *Settings) { s.Convergence = v })
	case "scale":
		if !(v >= 0.99 && v <= 1.01) {
			return errorf(t[2].Pos, "a scale factor of %s is too far from 1 for a map projection", t[2].Text)
		}
		p.change(func(s *Settings) { s.GridScale = v })
	default:
		return errorf(t[1].Pos, "expected convergence or scale, found %q", t[1].Text)
	}
	return nil
}
