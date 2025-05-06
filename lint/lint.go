// Package lint looks through a survey for the things a careful book
// checker would query before the survey is drawn up.
package lint

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/blunder"
	"github.com/craftbyte-dev/clinoline/extend"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Issue is one thing to look at, tied to the line it came from.
type Issue struct {
	Pos svy.Pos
	Msg string
}

func (i Issue) String() string { return i.Pos.String() + ": " + i.Msg }

// Options sets how strict the checks are.
type Options struct {
	// LongLeg is the length in metres over which a leg is queried. Zero
	// means 50.
	LongLeg float64
	// LoopLimit is the loop error, in percent, over which a loop is
	// queried. Zero means 2.
	LoopLimit float64
	// BlunderScore is the score over which a traverse is queried. Zero
	// means 3.
	BlunderScore float64
}

func (o Options) withDefaults() Options {
	if o.LongLeg <= 0 {
		o.LongLeg = 50
	}
	if o.LoopLimit <= 0 {
		o.LoopLimit = 2
	}
	if o.BlunderScore <= 0 {
		o.BlunderScore = 3
	}
	return o
}

// Check runs every check and returns the issues in file order.
func Check(root *svy.Survey, n *network.Network, opt Options) ([]Issue, error) {
	opt = opt.withDefaults()
	var out []Issue
	add := func(p svy.Pos, format string, args ...any) {
		out = append(out, Issue{Pos: p, Msg: fmt.Sprintf(format, args...)})
	}

	seen := map[[2]int]*svy.Leg{}
	for _, l := range n.Legs {
		src := l.Source
		f := l.Flags()
		if l.Backsight.Exceeds {
			add(src.Pos, "%s to %s: the back readings disagree, %v", src.From, src.To, l.Backsight)
		}
		if f&(svy.Splay|svy.Surface) == 0 && l.Vector.Len() > opt.LongLeg {
			add(src.Pos, "%s to %s is %.1f m, longer than %g m", src.From, src.To, l.Vector.Len(), opt.LongLeg)
		}
		if f&(svy.Splay|svy.Duplicate) != 0 || l.From == l.To {
			continue
		}
		key := [2]int{min(l.From, l.To), max(l.From, l.To)}
		if first, ok := seen[key]; ok {
			add(src.Pos, "%s to %s was read before at %d:%d; flag one of them duplicate if it is a repeat", src.From, src.To, first.Pos.Line, first.Pos.Col)
			continue
		}
		seen[key] = src
	}

	for _, l := range n.Loops() {
		if l.Error() <= opt.LoopLimit {
			continue
		}
		first := n.Legs[l.Steps[0].Leg].Source
		add(first.Pos, "a loop through %s misses by %.2f m, %.1f%% of its %.1f m", first.From, l.Misclosure.Len(), l.Error(), l.Length)
	}

	suspects, err := blunder.Find(n)
	if err != nil {
		return nil, err
	}
	for _, s := range suspects {
		if s.Score <= opt.BlunderScore {
			continue
		}
		g := s.Guesses[0]
		src := n.Legs[g.Leg].Source
		what := "no single reading explains it"
		if g.Kind != blunder.Unexplained {
			what = "perhaps " + g.Kind.String()
		}
		add(src.Pos, "%s to %s is on a traverse that disagrees with the rest by %.2f m, %s", src.From, src.To, s.Gap.Len(), what)
	}

	if n.Fixed() > 0 {
		res, err := adjust.Adjust(n)
		if err != nil {
			return nil, err
		}
		for _, i := range res.Floating {
			add(firstLeg(n, i), "nothing ties the piece of cave holding %s to the fixed stations", n.Stations[i].Name)
		}
	}
	adj := n.Adjacent()
	root.Walk(func(s *svy.Survey) {
		for _, f := range s.Fixes {
			i, _ := n.Lookup(f.Station)
			if len(adj[i]) == 0 {
				add(f.Pos, "%s is fixed but no leg reaches it", f.Station)
			}
		}
		for _, e := range s.Equates {
			for _, name := range e.Stations {
				i, _ := n.Lookup(name)
				if len(adj[i]) == 0 {
					add(e.Pos, "%s is equated but no leg reaches it", name)
				}
			}
		}
	})
	_, wp := passage.Collect(root, n)
	_, ep := extend.Collect(root, n)
	for _, p := range append(wp, ep...) {
		add(p.Pos, "%s", p.Msg)
	}

	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Pos, out[j].Pos
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
	return out, nil
}

// firstLeg finds where a station is first used, for pointing at it.
func firstLeg(n *network.Network, station int) svy.Pos {
	for _, l := range n.Legs {
		if l.From == station || l.To == station {
			return l.Source.Pos
		}
	}
	return svy.Pos{}
}
