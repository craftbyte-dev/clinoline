package stats

import (
	"math"
	"sort"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Lead is an open question in the cave: a station marked as a lead, dig,
// aven, sump or choke that has not since been marked closed.
type Lead struct {
	Mark    svy.Mark
	Station int
	At      geom.Vec3
	// Depth is how far below the highest entrance it lies, when an
	// entrance is marked.
	Depth    float64
	HasDepth bool
}

// Leads lists the open leads, deepest first when there is an entrance to
// measure from, otherwise in file order. Marks naming a station no leg
// reaches are returned apart.
func Leads(root *svy.Survey, n *network.Network, at []geom.Vec3) ([]Lead, []svy.Mark) {
	var marks []svy.Mark
	root.Walk(func(s *svy.Survey) { marks = append(marks, s.Marks...) })
	var lost []svy.Mark
	top, hasTop := 0.0, false
	open := map[int]Lead{}
	var order []int
	for _, m := range marks {
		i, ok := n.Lookup(m.Station)
		if !ok {
			lost = append(lost, m)
			continue
		}
		switch m.Kind {
		case "entrance":
			if !hasTop || at[i].Z > top {
				top, hasTop = at[i].Z, true
			}
		case "closed":
			delete(open, i)
		default:
			if _, seen := open[i]; !seen {
				order = append(order, i)
			}
			open[i] = Lead{Mark: m, Station: i, At: at[i]}
		}
	}
	var out []Lead
	for _, i := range order {
		l, ok := open[i]
		if !ok {
			continue
		}
		delete(open, i) // a station marked twice is listed once
		if hasTop {
			l.Depth, l.HasDepth = top-l.At.Z, true
		}
		out = append(out, l)
	}
	if hasTop {
		// to the millimetre, so leads at one level stay in file order
		mm := func(d float64) float64 { return math.Round(d * 1000) }
		sort.SliceStable(out, func(a, b int) bool { return mm(out[a].Depth) > mm(out[b].Depth) })
	}
	return out, lost
}
