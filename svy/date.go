package svy

import (
	"strings"
	"time"
)

// Dates is when a survey trip took place: a single day, or the first and
// last days of a trip that ran over several. The zero value means the
// survey is undated.
type Dates struct {
	First, Last time.Time
}

// IsZero reports whether no date was given.
func (d Dates) IsZero() bool { return d.First.IsZero() }

// Mid is the middle of the trip, used when something changes with time.
func (d Dates) Mid() time.Time {
	return d.First.Add(d.Last.Sub(d.First) / 2)
}

func (d Dates) String() string {
	if d.IsZero() {
		return "undated"
	}
	if d.First.Equal(d.Last) {
		return d.First.Format(time.DateOnly)
	}
	return d.First.Format(time.DateOnly) + " to " + d.Last.Format(time.DateOnly)
}

// Member is one person on a survey team and the jobs they did.
type Member struct {
	Name  string
	Roles []string
}

var roles = map[string]bool{
	"tape": true, "compass": true, "clino": true, "book": true,
	"instruments": true, "sketch": true, "lights": true, "dog": true, "station": true,
}

// earliest is as far back as a survey date is believed: there was cave
// surveying before 1700, but not with a clinometer.
var earliest = time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC)

func parseDate(t Token) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, t.Text)
	if err != nil {
		return time.Time{}, errorf(t.Pos, "%q is not a date written as YYYY-MM-DD", t.Text)
	}
	if d.Before(earliest) {
		return time.Time{}, errorf(t.Pos, "%s is too early to be a survey date", t.Text)
	}
	return d, nil
}

// date reads "date 2025-02-14" or "date 2025-02-14 2025-02-16".
func (p *parser) date(l Line) error {
	t := l.Tokens
	if len(t) != 2 && len(t) != 3 {
		return errorf(l.Pos(), "date takes a day, or the first and last days of the trip")
	}
	first, err := parseDate(t[1])
	if err != nil {
		return err
	}
	last := first
	if len(t) == 3 {
		if last, err = parseDate(t[2]); err != nil {
			return err
		}
		if last.Before(first) {
			return errorf(t[2].Pos, "the trip cannot end before it starts")
		}
		if last.Sub(first) > 60*24*time.Hour {
			return errorf(t[2].Pos, "a trip of more than 60 days should be split into surveys")
		}
	}
	d := Dates{First: first, Last: last}
	p.top().survey.Date = d
	p.change(func(s *Settings) { s.Date = d })
	return nil
}

// team reads `team "A. Rees" tape book`. The roles may be left out.
func (p *parser) team(l Line) error {
	t := l.Tokens
	if len(t) < 2 {
		return errorf(l.Pos(), "team takes a name, then what they did")
	}
	name := strings.TrimSpace(t[1].Text)
	if name == "" {
		return errorf(t[1].Pos, "a team member needs a name")
	}
	s := p.top().survey
	for _, m := range s.Team {
		if m.Name == name {
			return errorf(t[1].Pos, "%s is already on the team", name)
		}
	}
	m := Member{Name: name}
	for _, tok := range t[2:] {
		r := strings.ToLower(tok.Text)
		if !roles[r] {
			return errorf(tok.Pos, "unknown role %q", tok.Text)
		}
		m.Roles = append(m.Roles, r)
	}
	s.Team = append(s.Team, m)
	return nil
}
