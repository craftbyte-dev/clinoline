package stats

import (
	"sort"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Move is a station found in both reductions, and how far it went.
type Move struct {
	Name     string
	From, To geom.Vec3
}

// By is the displacement from the old position to the new.
func (m Move) By() geom.Vec3 { return m.To.Sub(m.From) }

// Change is what differs between two reductions of a survey.
type Change struct {
	// Moved lists the stations that moved more than the threshold, most
	// first.
	Moved []Move
	// Added and Removed are station names found in only one of them.
	Added, Removed []string
	// Same counts the stations that stayed within the threshold.
	Same int
}

// Compare matches the stations of two reductions by name. Splay ends are
// left out, since their names are made up afresh on every reading.
func Compare(old *network.Network, oldAt []geom.Vec3, cur *network.Network, curAt []geom.Vec3, threshold float64) Change {
	var c Change
	for i, s := range cur.Stations {
		if svy.Anonymous(s.Name) {
			continue
		}
		j, ok := old.Lookup(s.Name)
		if !ok {
			c.Added = append(c.Added, s.Name)
			continue
		}
		m := Move{Name: s.Name, From: oldAt[j], To: curAt[i]}
		if m.By().Len() > threshold {
			c.Moved = append(c.Moved, m)
		} else {
			c.Same++
		}
	}
	for _, s := range old.Stations {
		if svy.Anonymous(s.Name) {
			continue
		}
		if _, ok := cur.Lookup(s.Name); !ok {
			c.Removed = append(c.Removed, s.Name)
		}
	}
	sort.SliceStable(c.Moved, func(a, b int) bool { return c.Moved[a].By().Len() > c.Moved[b].By().Len() })
	sort.Strings(c.Added)
	sort.Strings(c.Removed)
	return c
}
