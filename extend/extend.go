// Package extend lays a survey out as an extended elevation: the cave
// unrolled onto one vertical sheet, with each leg's plan length laid out
// left or right so the passage reads as a section from end to end.
package extend

import (
	"math"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Elevation gives every station a distance along the sheet and its
// height. Stations of a piece of cave with nothing to start from are
// placed at zero.
type Elevation struct {
	X, Z []float64
	// Dir is +1 where the drawing runs right from a station and -1 where
	// it runs left.
	Dir []int
}

// Collect gathers the extend lines of the survey by station index, and
// the ones naming a station no leg reaches.
func Collect(root *svy.Survey, n *network.Network) (map[int]svy.Direction, []*svy.Error) {
	out := map[int]svy.Direction{}
	var problems []*svy.Error
	root.Walk(func(s *svy.Survey) {
		for _, e := range s.Extends {
			i, ok := n.Lookup(e.Station)
			if !ok {
				problems = append(problems, &svy.Error{Pos: e.Pos, Msg: "extend for " + e.Station + ", which no leg reaches"})
				continue
			}
			out[i] = e.Dir
		}
	})
	return out, problems
}

// Lay out the elevation. Each piece of cave is walked depth first from
// its first fixed station, or its first station, along the legs in file
// order. A leg leaving a station is drawn in that station's direction,
// which it takes from the station it was reached from unless an extend
// line sets it. Splays are projected onto the direction of the passage at
// their station, so they show the passage height but do not stretch the
// sheet. A leg closing a loop joins whatever places its ends were given.
func Lay(n *network.Network, at []geom.Vec3, dirs map[int]svy.Direction) Elevation {
	e := Elevation{
		X:   make([]float64, len(n.Stations)),
		Z:   make([]float64, len(n.Stations)),
		Dir: make([]int, len(n.Stations)),
	}
	for i := range at {
		e.Z[i] = at[i].Z
	}
	adj := n.Adjacent()
	seen := make([]bool, len(n.Stations))
	// along is the plan direction of the passage at a station, used to
	// project its splays
	along := make([]geom.Vec3, len(n.Stations))
	apply := func(s, inherited int) int {
		switch d, ok := dirs[s]; {
		case !ok:
			return inherited
		case d == svy.Left:
			return -1
		case d == svy.Right:
			return 1
		default:
			return -inherited
		}
	}
	var visit func(s int)
	visit = func(s int) {
		for _, li := range adj[s] {
			l := n.Legs[li]
			next := l.To
			if next == s {
				next = l.From
			}
			if seen[next] {
				continue
			}
			v := at[next].Sub(at[s])
			if l.Flags()&svy.Splay != 0 {
				continue
			}
			seen[next] = true
			e.X[next] = e.X[s] + float64(e.Dir[s])*v.HLen()
			e.Dir[next] = apply(next, e.Dir[s])
			if h := v.HLen(); h > 1e-9 {
				along[next] = geom.Vec3{E: v.E / h, N: v.N / h}
				if along[s] == (geom.Vec3{}) {
					along[s] = along[next]
				}
			} else {
				along[next] = along[s]
			}
			visit(next)
		}
	}
	for _, comp := range n.Components() {
		start := comp[0]
		for _, i := range comp {
			if n.Stations[i].Fixed {
				start = i
				break
			}
		}
		seen[start] = true
		e.Dir[start] = apply(start, 1)
		visit(start)
		// splay ends, and anything only splays reach
		for changed := true; changed; {
			changed = false
			for _, l := range n.Legs {
				for _, pair := range [2][2]int{{l.From, l.To}, {l.To, l.From}} {
					s, next := pair[0], pair[1]
					if !seen[s] || seen[next] {
						continue
					}
					v := at[next].Sub(at[s])
					seen[next], changed = true, true
					e.X[next] = e.X[s] + float64(e.Dir[s])*v.Dot(along[s])
					e.Dir[next] = e.Dir[s]
					along[next] = along[s]
				}
			}
		}
	}
	return e
}

// Project lays the survey out as a projected elevation: the cave as seen
// from far off, looking along the given bearing, with nothing unrolled.
// Across the sheet runs the direction to the viewer's right, so looking
// north puts east to the right, as a plan would.
func Project(at []geom.Vec3, facing float64) Elevation {
	r := (facing + 90) * math.Pi / 180
	across := geom.Vec3{E: math.Sin(r), N: math.Cos(r)}
	e := Elevation{
		X:   make([]float64, len(at)),
		Z:   make([]float64, len(at)),
		Dir: make([]int, len(at)),
	}
	for i, p := range at {
		e.X[i] = p.Dot(across)
		e.Z[i] = p.Z
		e.Dir[i] = 1
	}
	return e
}
