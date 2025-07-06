// Package lint looks through a survey for the things a careful book
// checker would query before the survey is drawn up.
package lint

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/blunder"
	"github.com/craftbyte-dev/clinoline/extend"
	"github.com/craftbyte-dev/clinoline/geom"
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
	// Coincident is how close, in metres, two stations with no leg between
	// them may come before they are queried as a missing equate. Zero
	// means 0.05.
	Coincident float64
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
	if o.Coincident <= 0 {
		o.Coincident = 0.05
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

	res, err := adjust.Adjust(n)
	if err != nil {
		return nil, err
	}
	if n.Fixed() > 0 {
		for _, i := range res.Floating {
			add(firstLeg(n, i), "nothing ties the piece of cave holding %s to the fixed stations", n.Stations[i].Name)
		}
	}
	for _, p := range coincident(n, res.At, opt.Coincident) {
		a, b := n.Stations[p[0]].Name, n.Stations[p[1]].Name
		add(firstLeg(n, p[1]), "%s and %s are %.3f m apart with no leg between them; should they be equated?", a, b, res.At[p[0]].Sub(res.At[p[1]]).Len())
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

// coincident finds pairs of stations closer than tol with no leg between
// them, which is how a forgotten equate shows once the survey is reduced.
// Splay ends are left out, and so are pairs whose positions are not in the
// same frame: a piece of cave with nothing fixed starts at the origin, so
// it can only be compared with itself. Stations are dropped into cells
// tol wide, so only neighbouring cells need comparing.
func coincident(n *network.Network, at []geom.Vec3, tol float64) [][2]int {
	joined := map[[2]int]bool{}
	for _, l := range n.Legs {
		joined[[2]int{min(l.From, l.To), max(l.From, l.To)}] = true
	}
	// frame is the piece of cave a station is in, or -1 for every piece
	// tied to the fixes, which share the fixes' coordinates
	frame := make([]int, len(n.Stations))
	for k, comp := range n.Components() {
		f := k
		for _, i := range comp {
			if n.Stations[i].Fixed {
				f = -1
			}
		}
		for _, i := range comp {
			frame[i] = f
		}
	}
	cell := func(p geom.Vec3) [3]int {
		return [3]int{int(math.Floor(p.E / tol)), int(math.Floor(p.N / tol)), int(math.Floor(p.Z / tol))}
	}
	grid := map[[3]int][]int{}
	var out [][2]int
	for i, s := range n.Stations {
		if svy.Anonymous(s.Name) {
			continue
		}
		c := cell(at[i])
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				for dz := -1; dz <= 1; dz++ {
					for _, j := range grid[[3]int{c[0] + dx, c[1] + dy, c[2] + dz}] {
						if frame[i] == frame[j] && at[i].Sub(at[j]).Len() < tol && !joined[[2]int{j, i}] {
							out = append(out, [2]int{j, i})
						}
					}
				}
			}
		}
		grid[c] = append(grid[c], i)
	}
	return out
}
