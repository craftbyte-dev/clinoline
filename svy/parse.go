package svy

import (
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
)

type scope struct {
	survey   *Survey
	settings *Settings
	names    map[string]Pos
}

type parser struct {
	file   string
	stack  []*scope
	splays int
}

func (p *parser) top() *scope { return p.stack[len(p.stack)-1] }

// Parse reads a survey file. It stops at the first problem and returns it
// as an *Error.
func Parse(file, text string) (*Survey, error) {
	lines, err := Lex(file, text)
	if err != nil {
		return nil, err
	}
	root := &Survey{Pos: Pos{File: file, Line: 1, Col: 1}}
	p := &parser{file: file}
	p.stack = []*scope{{survey: root, settings: &Settings{Order: normalOrder}, names: map[string]Pos{}}}
	for _, l := range lines {
		if err := p.line(l); err != nil {
			return nil, err
		}
	}
	if len(p.stack) > 1 {
		s := p.top().survey
		return nil, errorf(s.Pos, "survey %s is not ended", s.Name)
	}
	return root, nil
}

func (p *parser) line(l Line) error {
	switch l.Keyword() {
	case "survey":
		return p.begin(l)
	case "end":
		return p.end(l)
	case "fix":
		return p.fix(l)
	case "equate":
		return p.equate(l)
	case "units":
		return p.units(l)
	case "calibrate":
		return p.calibrate(l)
	case "declination":
		return p.declination(l)
	case "backs":
		return p.backs(l)
	case "tolerance":
		return p.tolerance(l)
	case "sd":
		return p.sd(l)
	case "date":
		return p.date(l)
	case "team":
		return p.team(l)
	case "magnetic":
		return p.magnetic(l)
	case "walls":
		return p.walls(l)
	case "extend":
		return p.extend(l)
	case "data":
		return p.data(l)
	case "flags":
		return p.flags(l)
	}
	return p.row(l)
}

func (p *parser) begin(l Line) error {
	if len(l.Tokens) != 2 {
		return errorf(l.Pos(), "survey takes one name")
	}
	name := l.Tokens[1]
	if !validName(name.Text, false) {
		return errorf(name.Pos, "%q is not a survey name", name.Text)
	}
	parent := p.top()
	if at, ok := parent.names[name.Text]; ok {
		return errorf(name.Pos, "survey %s is already defined at %d:%d", name.Text, at.Line, at.Col)
	}
	parent.names[name.Text] = name.Pos
	path := append(append([]string{}, parent.survey.Path...), name.Text)
	s := &Survey{Name: name.Text, Path: path, Pos: l.Pos(), Date: parent.survey.Date}
	parent.survey.Surveys = append(parent.survey.Surveys, s)
	p.stack = append(p.stack, &scope{survey: s, settings: parent.settings, names: map[string]Pos{}})
	return nil
}

func (p *parser) end(l Line) error {
	if len(p.stack) == 1 {
		return errorf(l.Pos(), "end with no survey to end")
	}
	s := p.top().survey
	switch len(l.Tokens) {
	case 1:
	case 2:
		if l.Tokens[1].Text != s.Name {
			return errorf(l.Tokens[1].Pos, "end %s does not match survey %s", l.Tokens[1].Text, s.Name)
		}
	default:
		return errorf(l.Tokens[2].Pos, "end takes at most the survey name")
	}
	p.stack = p.stack[:len(p.stack)-1]
	return nil
}

func (p *parser) fix(l Line) error {
	if len(l.Tokens) != 5 {
		return errorf(l.Pos(), "fix takes a station and its east, north and height")
	}
	st, err := p.station(l.Tokens[1])
	if err != nil {
		return err
	}
	var xyz [3]float64
	for i, t := range l.Tokens[2:] {
		v, err := strconv.ParseFloat(t.Text, 64)
		if err != nil || v != v || v > 1e8 || v < -1e8 {
			return errorf(t.Pos, "%q is not a coordinate", t.Text)
		}
		xyz[i] = v
	}
	s := p.top().survey
	s.Fixes = append(s.Fixes, Fix{Station: st, At: geom.Vec3{E: xyz[0], N: xyz[1], Z: xyz[2]}, Pos: l.Pos()})
	return nil
}

func (p *parser) equate(l Line) error {
	t := l.Tokens
	if len(t) < 3 {
		return errorf(l.Pos(), "equate takes two or more stations")
	}
	seen := map[string]bool{}
	var names []string
	for _, tok := range t[1:] {
		st, err := p.station(tok)
		if err != nil {
			return err
		}
		if seen[st] {
			return errorf(tok.Pos, "%s is named twice", tok.Text)
		}
		seen[st] = true
		names = append(names, st)
	}
	s := p.top().survey
	s.Equates = append(s.Equates, Equate{Stations: names, Pos: l.Pos()})
	return nil
}

// station gives the full name of a station written in the current survey.
// A plain name belongs to the current survey, and a dotted one reaches
// into a survey inside it. A leading slash names a station from the top
// of the file, which is how a survey refers to one outside itself.
func (p *parser) station(t Token) (string, error) {
	name, absolute := strings.CutPrefix(t.Text, "/")
	if !validName(name, true) {
		return "", errorf(t.Pos, "%q is not a station name", t.Text)
	}
	if absolute {
		return name, nil
	}
	return p.top().survey.Prefix() + name, nil
}

// validName allows letters, digits, underscores and hyphens, and dots
// between parts of a station name when dotted is set.
func validName(s string, dotted bool) bool {
	if s == "" {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if part == "" || (!dotted && part != s) {
			return false
		}
		for _, r := range part {
			ok := r == '_' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
			if !ok {
				return false
			}
		}
	}
	return s != "-"
}
