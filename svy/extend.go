package svy

import "strings"

// Direction is which way the extended elevation is drawn from a station.
type Direction int

const (
	// Right draws onwards to the right, the default.
	Right Direction = iota
	Left
	// Reverse turns round whichever way the drawing was going.
	Reverse
)

func (d Direction) String() string {
	return [...]string{"right", "left", "reverse"}[d]
}

// Extend sets the direction of the extended elevation from a station.
type Extend struct {
	Station string
	Dir     Direction
	Pos     Pos
}

// extend reads "extend left A7".
func (p *parser) extend(l Line) error {
	t := l.Tokens
	if len(t) != 3 {
		return errorf(l.Pos(), "extend takes left, right or reverse, then a station")
	}
	var d Direction
	switch strings.ToLower(t[1].Text) {
	case "right":
		d = Right
	case "left":
		d = Left
	case "reverse":
		d = Reverse
	default:
		return errorf(t[1].Pos, "expected left, right or reverse, found %q", t[1].Text)
	}
	st, err := p.station(t[2])
	if err != nil {
		return err
	}
	s := p.top().survey
	for _, e := range s.Extends {
		if e.Station == st {
			return errorf(t[2].Pos, "%s already has an extend at %d:%d", t[2].Text, e.Pos.Line, e.Pos.Col)
		}
	}
	s.Extends = append(s.Extends, Extend{Station: st, Dir: d, Pos: l.Pos()})
	return nil
}
