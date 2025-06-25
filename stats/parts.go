package stats

import (
	"math"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Part is one survey block's share of the cave.
type Part struct {
	Name   string
	Length float64
	Legs   int
	// Top and Bottom are the highest and lowest stations its own legs
	// reach, splay ends left out.
	Top, Bottom float64
}

// Parts breaks the surveyed length down by the survey blocks the legs were
// read in, in file order, leaving out blocks with no legs of their own.
func Parts(root *svy.Survey, n *network.Network, at []geom.Vec3) []Part {
	byLeg := map[*svy.Leg]network.Leg{}
	for _, l := range n.Legs {
		byLeg[l.Source] = l
	}
	var out []Part
	root.Walk(func(s *svy.Survey) {
		if len(s.Legs) == 0 {
			return
		}
		p := Part{Name: strings.TrimSuffix(s.Prefix(), "."), Top: math.Inf(-1), Bottom: math.Inf(1)}
		if p.Name == "" {
			p.Name = "(top level)"
		}
		for _, src := range s.Legs {
			l := byLeg[src]
			if counted(l.Flags()) {
				p.Length += l.Vector.Len()
				p.Legs++
			}
			for _, i := range []int{l.From, l.To} {
				if svy.Anonymous(n.Stations[i].Name) {
					continue
				}
				p.Top = math.Max(p.Top, at[i].Z)
				p.Bottom = math.Min(p.Bottom, at[i].Z)
			}
		}
		out = append(out, p)
	})
	return out
}
