package stats

import (
	"sort"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Trip is one survey block with legs of its own, with the length it
// added. The legs of surveys inside it count to those surveys.
type Trip struct {
	Name   string
	Date   svy.Dates
	Team   []svy.Member
	Length float64
	Legs   int
}

// Tally is the length surveyed under one heading: a year or a person.
type Tally struct {
	Key     string
	Surveys int
	Length  float64
}

// History is the record of who surveyed what and when.
type History struct {
	Trips    []Trip
	ByYear   []Tally
	ByPerson []Tally
}

// counted reports whether a leg adds to the surveyed length.
func counted(f svy.Flags) bool {
	return f&(svy.Splay|svy.Duplicate|svy.Surface) == 0
}

// Record builds the history of the survey. Years are in order with the
// undated last; people are by length, most first, then by name.
func Record(root *svy.Survey, n *network.Network) History {
	length := map[*svy.Leg]float64{}
	for _, l := range n.Legs {
		if counted(l.Flags()) {
			length[l.Source] = l.Vector.Len()
		}
	}
	var h History
	root.Walk(func(s *svy.Survey) {
		if len(s.Legs) == 0 {
			return
		}
		t := Trip{Name: strings.TrimSuffix(s.Prefix(), "."), Date: s.Date, Team: s.Team}
		if t.Name == "" {
			t.Name = "(top level)"
		}
		for _, l := range s.Legs {
			if m, ok := length[l]; ok {
				t.Length += m
				t.Legs++
			}
		}
		h.Trips = append(h.Trips, t)
	})

	years := map[string]*Tally{}
	people := map[string]*Tally{}
	add := func(m map[string]*Tally, key string, length float64) {
		x, ok := m[key]
		if !ok {
			x = &Tally{Key: key}
			m[key] = x
		}
		x.Surveys++
		x.Length += length
	}
	for _, t := range h.Trips {
		year := "undated"
		if !t.Date.IsZero() {
			year = strconv.Itoa(t.Date.First.Year())
		}
		add(years, year, t.Length)
		for _, m := range t.Team {
			add(people, m.Name, t.Length)
		}
	}
	for _, x := range years {
		h.ByYear = append(h.ByYear, *x)
	}
	sort.Slice(h.ByYear, func(i, j int) bool {
		a, b := h.ByYear[i].Key, h.ByYear[j].Key
		if (a == "undated") != (b == "undated") {
			return b == "undated"
		}
		return a < b
	})
	for _, x := range people {
		h.ByPerson = append(h.ByPerson, *x)
	}
	sort.Slice(h.ByPerson, func(i, j int) bool {
		a, b := h.ByPerson[i], h.ByPerson[j]
		if a.Length != b.Length {
			return a.Length > b.Length
		}
		return a.Key < b.Key
	})
	return h
}
