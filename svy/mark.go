package svy

import "strings"

// Mark labels a station with what is there: an entrance, or something
// still to be pushed.
type Mark struct {
	Kind    string
	Station string
	Note    string
	Pos     Pos
}

// MarkKinds are the labels a mark line may give. A lead, dig, aven,
// sump or choke is open until a closed mark on the same station.
var MarkKinds = []string{"entrance", "lead", "dig", "aven", "sump", "choke", "closed"}

// mark reads `mark lead A12 "low crawl, draughting"`.
func (p *parser) mark(l Line) error {
	t := l.Tokens
	if len(t) != 3 && len(t) != 4 {
		return errorf(l.Pos(), "mark takes a kind, a station and perhaps a note in quotes")
	}
	kind := strings.ToLower(t[1].Text)
	known := false
	for _, k := range MarkKinds {
		known = known || k == kind
	}
	if !known {
		return errorf(t[1].Pos, "unknown mark %q: use one of %s", t[1].Text, strings.Join(MarkKinds, ", "))
	}
	st, err := p.station(t[2])
	if err != nil {
		return err
	}
	m := Mark{Kind: kind, Station: st, Pos: l.Pos()}
	if len(t) == 4 {
		if !t[3].Quoted {
			return errorf(t[3].Pos, "put the note in quotes")
		}
		m.Note = t[3].Text
	}
	s := p.top().survey
	s.Marks = append(s.Marks, m)
	return nil
}
