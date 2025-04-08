package svy

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"
)

// Magnetic is one entry of a declination table: the declination in
// degrees, east positive, at a date. Clubs copy these from the national
// survey's figures for the cave's area.
type Magnetic struct {
	At          time.Time
	Declination float64
}

// reach is how far past either end of the table the declination is
// carried on at the end's rate before it is too uncertain to use.
const reach = 10 * 365.25 * 24 * time.Hour

// DeclinationAt interpolates the table at a date. Between entries it is
// linear in time. Beyond the ends it carries on at the rate of the
// nearest pair, for up to ten years.
func DeclinationAt(table []Magnetic, t time.Time) (float64, error) {
	switch len(table) {
	case 0:
		return 0, errors.New("there is no magnetic table to look the declination up in")
	case 1:
		if absDuration(t.Sub(table[0].At)) > reach {
			return 0, fmt.Errorf("%s is more than ten years from the only magnetic entry", t.Format(time.DateOnly))
		}
		return table[0].Declination, nil
	}
	first, last := table[0], table[len(table)-1]
	if t.Before(first.At.Add(-reach)) || t.After(last.At.Add(reach)) {
		return 0, fmt.Errorf("%s is more than ten years outside the magnetic table", t.Format(time.DateOnly))
	}
	i := sort.Search(len(table), func(i int) bool { return !table[i].At.Before(t) })
	switch {
	case i == 0:
		i = 1
	case i == len(table):
		i = len(table) - 1
	}
	a, b := table[i-1], table[i]
	f := float64(t.Sub(a.At)) / float64(b.At.Sub(a.At))
	return a.Declination + f*(b.Declination-a.Declination), nil
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// magnetic reads "magnetic 2010-01-01 -1.85" and adds it to the table.
func (p *parser) magnetic(l Line) error {
	t := l.Tokens
	if len(t) != 3 {
		return errorf(l.Pos(), "magnetic takes a date and the declination then, east positive")
	}
	at, err := parseDate(t[1])
	if err != nil {
		return err
	}
	v, err := strconv.ParseFloat(t[2].Text, 64)
	if err != nil || !(v >= -90 && v <= 90) {
		return errorf(t[2].Pos, "%q is not a declination between -90 and 90", t[2].Text)
	}
	for _, m := range p.top().settings.Magnetic {
		if m.At.Equal(at) {
			return errorf(t[1].Pos, "the magnetic table already has %s", t[1].Text)
		}
	}
	p.change(func(s *Settings) {
		next := append(append([]Magnetic(nil), s.Magnetic...), Magnetic{At: at, Declination: v})
		sort.Slice(next, func(i, j int) bool { return next[i].At.Before(next[j].At) })
		s.Magnetic = next
	})
	return nil
}
