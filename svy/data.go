package svy

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

// Column is one field of a row of readings.
type Column int

const (
	ColFrom Column = iota
	ColTo
	ColTape
	ColCompass
	ColClino
	// ColIgnore is a field the book has that clinoline does not use, such
	// as a running total or a note number.
	ColIgnore
	// ColFromDepth and ColToDepth are depth gauge readings at each end, in
	// place of the clino on a diving survey.
	ColFromDepth
	ColToDepth
	// ColEast, ColNorth and ColUp are the offsets of a cartesian leg.
	ColEast
	ColNorth
	ColUp
	// ColFromCount and ColToCount are a topofil counter's readings at each
	// end, in place of the tape.
	ColFromCount
	ColToCount
)

var columnNames = map[string]Column{
	"from": ColFrom, "to": ColTo,
	"tape": ColTape, "length": ColTape,
	"compass": ColCompass, "bearing": ColCompass,
	"clino": ColClino, "gradient": ColClino,
	"ignore":    ColIgnore,
	"fromdepth": ColFromDepth, "todepth": ColToDepth,
	"east": ColEast, "dx": ColEast, "north": ColNorth, "dy": ColNorth, "up": ColUp, "dz": ColUp,
	"fromcount": ColFromCount, "tocount": ColToCount,
}

func (c Column) String() string {
	return [...]string{"from", "to", "tape", "compass", "clino", "ignore", "fromdepth", "todepth", "east", "north", "up", "fromcount", "tocount"}[c]
}

// Order is the style of the rows and the order their fields are written.
type Order struct {
	Style   string
	Columns []Column
}

var normalOrder = Order{Style: "normal", Columns: []Column{ColFrom, ColTo, ColTape, ColCompass, ColClino}}

// styles are the kinds of row a data line can ask for, each with the
// fields it needs in their usual order.
var styles = map[string]Order{
	"normal":    normalOrder,
	"diving":    {Style: "diving", Columns: []Column{ColFrom, ColTo, ColTape, ColCompass, ColFromDepth, ColToDepth}},
	"cartesian": {Style: "cartesian", Columns: []Column{ColFrom, ColTo, ColEast, ColNorth, ColUp}},
	"topofil":   {Style: "topofil", Columns: []Column{ColFrom, ColTo, ColFromCount, ColToCount, ColCompass, ColClino}},
}

func (o Order) describe() string {
	var names []string
	for _, c := range o.Columns {
		names = append(names, c.String())
	}
	return strings.Join(names, ", ")
}

// Flags mark legs that are measured but are not passage in the usual
// sense. Each flag leaves the leg in the network but changes how it is
// counted.
type Flags uint8

const (
	// Splay legs run from a station to a point on the wall. They shape the
	// passage but are left out of lengths and loops.
	Splay Flags = 1 << iota
	// Duplicate legs repeat passage already surveyed, so they are left out
	// of the surveyed length.
	Duplicate
	// Surface legs run above ground between entrances.
	Surface
)

var flagNames = []struct {
	f    Flags
	name string
}{{Splay, "splay"}, {Duplicate, "duplicate"}, {Surface, "surface"}}

func (f Flags) String() string {
	var names []string
	for _, n := range flagNames {
		if f&n.f != 0 {
			names = append(names, n.name)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, " ")
}

// Anonymous reports whether a station name was made up for the far end of
// a splay written with a hyphen. Such names cannot be written in a file.
func Anonymous(station string) bool {
	return strings.Contains(station, "~")
}

func (p *parser) data(l Line) error {
	t := l.Tokens
	if len(t) < 2 {
		return errorf(l.Pos(), "data takes a style, then the fields of a row in order")
	}
	style := strings.ToLower(t[1].Text)
	def, ok := styles[style]
	if !ok {
		return errorf(t[1].Pos, "unknown data style %q", t[1].Text)
	}
	if len(t) == 2 {
		p.change(func(s *Settings) { s.Order = def })
		return nil
	}
	o := Order{Style: style}
	seen := map[Column]bool{}
	for _, tok := range t[2:] {
		c, ok := columnNames[strings.ToLower(tok.Text)]
		if !ok {
			return errorf(tok.Pos, "unknown field %q for %s data", tok.Text, style)
		}
		if seen[c] && c != ColIgnore {
			return errorf(tok.Pos, "%s is given twice", c)
		}
		if c != ColIgnore && !slices.Contains(def.Columns, c) {
			return errorf(tok.Pos, "%s data has no %s field", style, c)
		}
		seen[c] = true
		o.Columns = append(o.Columns, c)
	}
	for _, need := range def.Columns {
		if !seen[need] {
			return errorf(l.Pos(), "%s data needs the %s field", style, need)
		}
	}
	p.change(func(s *Settings) { s.Order = o })
	return nil
}

func (p *parser) flags(l Line) error {
	t := l.Tokens
	if len(t) < 2 {
		return errorf(l.Pos(), "flags takes none or one or more of splay, duplicate and surface")
	}
	var f Flags
	for i, tok := range t[1:] {
		name := strings.ToLower(tok.Text)
		if name == "none" {
			if len(t) != 2 || i != 0 {
				return errorf(tok.Pos, "none cannot be mixed with other flags")
			}
			continue
		}
		found := false
		for _, n := range flagNames {
			if n.name == name {
				f |= n.f
				found = true
			}
		}
		if !found {
			return errorf(tok.Pos, "unknown flag %q", tok.Text)
		}
	}
	p.change(func(s *Settings) { s.Flags = f })
	return nil
}

func (p *parser) row(l Line) error {
	set := p.top().settings
	order := set.Order
	t := l.Tokens
	if len(t) != len(order.Columns) {
		return errorf(l.Pos(), "a row needs %s, found %d words", order.describe(), len(t))
	}
	if _, err := set.DeclinationNow(); err != nil {
		return errorf(l.Pos(), "%v", err)
	}
	field := map[Column]Token{}
	for i, c := range order.Columns {
		field[c] = t[i]
	}
	leg := &Leg{Pos: l.Pos(), Settings: set, Flags: set.Flags}
	var err error
	if leg.From, err = p.station(field[ColFrom]); err != nil {
		return err
	}
	if field[ColTo].Text == "-" && !field[ColTo].Quoted {
		p.splays++
		leg.To = fmt.Sprintf("%s~%d", p.top().survey.Prefix(), p.splays)
		leg.Flags |= Splay
	} else if leg.To, err = p.station(field[ColTo]); err != nil {
		return err
	}
	if leg.From == leg.To {
		return errorf(field[ColTo].Pos, "a leg cannot run from %s to itself", field[ColTo].Text)
	}
	if order.Style == "cartesian" {
		return p.cartesian(leg, field)
	}
	var tape float64
	if order.Style == "topofil" {
		counts, err := counter(field, set.Units.Counter)
		if err != nil {
			return err
		}
		leg.Counts = &counts
		tape = counts[1] - counts[0]
	} else if tape, err = measure.ParseLength(field[ColTape].Text, set.Units.Tape); err != nil {
		return errorf(field[ColTape].Pos, "%v", err)
	}
	foreC, backC, err := split(field[ColCompass])
	if err != nil {
		return err
	}
	if order.Style == "diving" {
		return p.diving(l, leg, tape, foreC, backC, field)
	}
	foreK, backK, err := split(field[ColClino])
	if err != nil {
		return err
	}
	if leg.Fore, err = reading(tape, foreC, foreK, set.Units.Compass, set.Units.Clino); err != nil {
		return err
	}
	if backC.Text != "" || backK.Text != "" {
		if backK.Text == "" {
			return errorf(field[ColClino].Pos, "a back compass needs a back clino too")
		}
		back, err := reading(tape, backC, backK, set.Units.BackCompass, set.Units.BackClino)
		if err != nil {
			return err
		}
		leg.Back = &back
	}
	s := p.top().survey
	s.Legs = append(s.Legs, leg)
	return nil
}

// split reads "fore/back" into its two halves. A word with no slash has
// an empty back.
func split(t Token) (Token, Token, error) {
	fore, back, ok := strings.Cut(t.Text, "/")
	if !ok {
		return t, Token{}, nil
	}
	if strings.Contains(back, "/") {
		return Token{}, Token{}, errorf(t.Pos, "%q has more than one slash", t.Text)
	}
	if fore == "" || back == "" {
		return Token{}, Token{}, errorf(t.Pos, "%q needs a reading each side of the slash", t.Text)
	}
	bp := t.Pos
	bp.Col += len([]rune(fore)) + 1
	return Token{Text: fore, Pos: t.Pos}, Token{Text: back, Pos: bp}, nil
}

func reading(tape float64, compass, clino Token, cu, ku measure.AngleUnit) (shot.Reading, error) {
	r := shot.Reading{Tape: tape}
	k, err := measure.ParseClino(clino.Text, ku)
	if err != nil {
		return r, errorf(clino.Pos, "%v", err)
	}
	r.Clino = k
	if compass.Text == "" {
		return r, nil
	}
	if compass.Text == "-" {
		if !k.IsVertical() {
			return r, errorf(compass.Pos, "only a vertical leg may leave out the compass")
		}
		return r, nil
	}
	c, err := measure.ParseBearing(compass.Text, cu)
	if err != nil {
		return r, errorf(compass.Pos, "%v", err)
	}
	r.Compass, r.HasCompass = c, true
	return r, nil
}

// diving finishes a row of diving data. The leg keeps its two depths and
// takes its slope from them when it is reduced; a level clino stands in
// until then.
func (p *parser) diving(l Line, leg *Leg, tape float64, foreC, backC Token, field map[Column]Token) error {
	set := leg.Settings
	var depths [2]float64
	for i, c := range []Column{ColFromDepth, ColToDepth} {
		tok := field[c]
		d, err := measure.ParseLength(tok.Text, set.Units.Depth)
		if err != nil {
			return errorf(tok.Pos, "depth: %v", err)
		}
		depths[i] = d
	}
	if dz := math.Abs(depths[1] - depths[0]); dz > tape+0.1 {
		return errorf(field[ColToDepth].Pos, "the depth changes by %.2f m on a %.2f m leg", dz, tape)
	}
	level := Token{Text: "0", Pos: field[ColFromDepth].Pos}
	if foreC.Text == "-" {
		return errorf(foreC.Pos, "a diving leg needs a compass reading")
	}
	var err error
	if leg.Fore, err = reading(tape, foreC, level, set.Units.Compass, measure.Degrees); err != nil {
		return err
	}
	if backC.Text != "" {
		back, err := reading(tape, backC, level, set.Units.BackCompass, measure.Degrees)
		if err != nil {
			return err
		}
		leg.Back = &back
	}
	leg.Depths = &depths
	s := p.top().survey
	s.Legs = append(s.Legs, leg)
	return nil
}

// cartesian finishes a row of offsets, read in the tape's units. They are
// taken as already pointing at the north the survey is drawn to, so no
// declination is applied.
func (p *parser) cartesian(leg *Leg, field map[Column]Token) error {
	var v [3]float64
	for i, c := range []Column{ColEast, ColNorth, ColUp} {
		tok := field[c]
		text, negative := strings.CutPrefix(tok.Text, "-")
		m, err := measure.ParseLength(text, leg.Settings.Units.Tape)
		if err != nil {
			return errorf(tok.Pos, "%s: %v", c, err)
		}
		if negative {
			m = -m
		}
		v[i] = m
	}
	off := geom.Vec3{E: v[0], N: v[1], Z: v[2]}
	leg.Offset = &off
	leg.Fore = shot.Reading{Tape: off.Len()}
	s := p.top().survey
	s.Legs = append(s.Legs, leg)
	return nil
}

// counter reads the two counter readings of a topofil row. The thread is
// paid out as the surveyor walks, so the count must not go down; a
// counter that was reset is shown by starting the next row from zero.
func counter(field map[Column]Token, unit measure.LengthUnit) ([2]float64, error) {
	var c [2]float64
	for i, col := range []Column{ColFromCount, ColToCount} {
		tok := field[col]
		v, err := strconv.ParseFloat(tok.Text, 64)
		if err != nil || !(v >= 0 && v < 1e6) {
			return c, errorf(tok.Pos, "%q is not a counter reading", tok.Text)
		}
		c[i] = unit.Metres(v)
	}
	if c[1] < c[0] {
		return c, errorf(field[ColToCount].Pos, "the counter went back from %s to %s", field[ColFromCount].Text, field[ColToCount].Text)
	}
	if c[1]-c[0] > measure.MaxLength {
		return c, errorf(field[ColToCount].Pos, "a leg of %.0f m on the counter is too long", c[1]-c[0])
	}
	return c, nil
}
