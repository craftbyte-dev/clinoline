package svy

import (
	"strings"

	"github.com/craftbyte-dev/clinoline/measure"
)

// Walls is the distance from a station to the passage walls, roof and
// floor, measured square to the passage. A side that was not measured is
// marked missing rather than taken as zero.
type Walls struct {
	Station string
	// Left, Right, Up and Down are in metres.
	Left, Right, Up, Down float64
	// Has says which of the four were measured, in the same order.
	Has [4]bool
	Pos Pos
}

// walls reads "walls A3 1.2 0.8 2.5 0.3", in the tape's units, with a
// hyphen for a side that was not measured.
func (p *parser) walls(l Line) error {
	t := l.Tokens
	if len(t) != 6 {
		return errorf(l.Pos(), "walls takes a station then left, right, up and down")
	}
	st, err := p.station(t[1])
	if err != nil {
		return err
	}
	s := p.top().survey
	for _, w := range s.Walls {
		if w.Station == st {
			return errorf(t[1].Pos, "%s already has walls at %d:%d", t[1].Text, w.Pos.Line, w.Pos.Col)
		}
	}
	w := Walls{Station: st, Pos: l.Pos()}
	unit := p.top().settings.Units.Tape
	var v [4]float64
	for i, tok := range t[2:] {
		if strings.TrimSpace(tok.Text) == "-" {
			continue
		}
		m, err := measure.ParseLength(tok.Text, unit)
		if err != nil {
			return errorf(tok.Pos, "%v", err)
		}
		if m > 200 {
			return errorf(tok.Pos, "%s is too far for a wall, use splays for a chamber", tok.Text)
		}
		v[i], w.Has[i] = m, true
	}
	w.Left, w.Right, w.Up, w.Down = v[0], v[1], v[2], v[3]
	s.Walls = append(s.Walls, w)
	return nil
}
