package svy

import (
	"errors"
	"io/fs"
	"path"
	"sort"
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
	// fsys is where included files are read from, and including holds the
	// files being read now, outermost first, to catch an include loop.
	fsys      fs.FS
	including []string
	errs      ErrorList
}

// MaxErrors is how many problems a file may have before reading stops.
const MaxErrors = 20

// errStop ends the reading once there are too many problems.
var errStop = errors.New("too many problems")

// fail records a problem and says whether to go on.
func (p *parser) fail(err error) error {
	var e *Error
	if !errors.As(err, &e) {
		return err
	}
	p.errs = append(p.errs, e)
	if len(p.errs) >= MaxErrors {
		return errStop
	}
	return nil
}

func (p *parser) top() *scope { return p.stack[len(p.stack)-1] }

// Parse reads a survey from text. A line with a problem is skipped and
// reading goes on, so every problem can be put right in one pass; they
// come back together as an ErrorList, up to MaxErrors of them. A file read
// this way cannot include others.
func Parse(file, text string) (*Survey, error) {
	return parse(nil, file, text)
}

// ParseFile reads a survey file from fsys, following its include lines.
// Included names are relative to the file that includes them, written with
// forward slashes, and may not climb out of fsys.
func ParseFile(fsys fs.FS, name string) (*Survey, error) {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return parse(fsys, name, string(b))
}

// ParseWith reads text already in hand as the file name in fsys, so its
// include lines are followed from there.
func ParseWith(fsys fs.FS, name, text string) (*Survey, error) {
	return parse(fsys, name, text)
}

func parse(fsys fs.FS, file, text string) (*Survey, error) {
	root := &Survey{Pos: Pos{File: file, Line: 1, Col: 1}}
	p := &parser{file: file, fsys: fsys}
	p.stack = []*scope{{survey: root, settings: &Settings{Order: normalOrder}, names: map[string]Pos{}}}
	if err := p.run(file, text); err != nil && err != errStop {
		return nil, err
	}
	if len(p.stack) > 1 && len(p.errs) < MaxErrors {
		s := p.top().survey
		p.errs = append(p.errs, errorf(s.Pos, "survey %s is not ended", s.Name))
	}
	if len(p.errs) > 0 {
		return nil, p.errs
	}
	return root, nil
}

// run reads the lines of one file into the current scope.
func (p *parser) run(file, text string) error {
	lines, err := Lex(file, text)
	if err != nil {
		return p.fail(err)
	}
	p.including = append(p.including, file)
	defer func() { p.including = p.including[:len(p.including)-1] }()
	depth := len(p.stack)
	for _, l := range lines {
		if err := p.line(l); err != nil {
			if err := p.fail(err); err != nil {
				return err
			}
		}
	}
	if len(p.including) > 1 && len(p.stack) > depth {
		s := p.top().survey
		// close what the file left open, so the includer reads on in the
		// survey it was in
		p.stack = p.stack[:depth]
		return p.fail(errorf(s.Pos, "survey %s is not ended before the end of %s", s.Name, file))
	}
	return nil
}

// directives maps each keyword to the method that reads its line. A line
// whose first word is none of these is a row of readings.
var directives map[string]func(*parser, Line) error

func init() {
	directives = map[string]func(*parser, Line) error{
		"survey":      (*parser).begin,
		"end":         (*parser).end,
		"fix":         (*parser).fix,
		"equate":      (*parser).equate,
		"units":       (*parser).units,
		"calibrate":   (*parser).calibrate,
		"declination": (*parser).declination,
		"backs":       (*parser).backs,
		"tolerance":   (*parser).tolerance,
		"sd":          (*parser).sd,
		"date":        (*parser).date,
		"team":        (*parser).team,
		"magnetic":    (*parser).magnetic,
		"walls":       (*parser).walls,
		"extend":      (*parser).extend,
		"data":        (*parser).data,
		"flags":       (*parser).flags,
		"include":     (*parser).include,
		"grid":        (*parser).grid,
		"mark":        (*parser).mark,
	}
}

// Keywords lists every directive keyword, in alphabetical order.
func Keywords() []string {
	out := make([]string, 0, len(directives))
	for k := range directives {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (p *parser) line(l Line) error {
	if d, ok := directives[l.Keyword()]; ok {
		return d(p, l)
	}
	return p.row(l)
}

// include reads `include "upper/streamway.svy"` into the current survey,
// as if its lines were written here.
func (p *parser) include(l Line) error {
	t := l.Tokens
	if len(t) != 2 {
		return errorf(l.Pos(), "include takes one file name")
	}
	if p.fsys == nil {
		return errorf(l.Pos(), "this survey was not read from a file, so it cannot include one")
	}
	here := p.including[len(p.including)-1]
	name := path.Join(path.Dir(here), strings.ReplaceAll(t[1].Text, "\\", "/"))
	if !fs.ValidPath(name) {
		return errorf(t[1].Pos, "%s is outside the folder of the first file", t[1].Text)
	}
	for _, f := range p.including {
		if f == name {
			return errorf(t[1].Pos, "%s includes itself, by way of %s", name, strings.Join(p.including, " then "))
		}
	}
	b, err := fs.ReadFile(p.fsys, name)
	if err != nil {
		return errorf(t[1].Pos, "cannot read %s", name)
	}
	return p.run(name, string(b))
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
