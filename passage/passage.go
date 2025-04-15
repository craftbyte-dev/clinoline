// Package passage turns the wall measurements taken at stations into the
// outline of the passage, for drawing and for measuring its size.
package passage

import (
	"math"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Collect gathers the walls measured in the survey, by station index. A
// name that is not in the network is skipped, and the problem returned so
// it can be reported.
func Collect(root *svy.Survey, n *network.Network) (map[int]svy.Walls, []*svy.Error) {
	out := map[int]svy.Walls{}
	var problems []*svy.Error
	root.Walk(func(s *svy.Survey) {
		for _, w := range s.Walls {
			i, ok := n.Lookup(w.Station)
			if !ok {
				problems = append(problems, &svy.Error{Pos: w.Pos, Msg: "walls for " + w.Station + ", which no leg reaches"})
				continue
			}
			if _, dup := out[i]; dup {
				problems = append(problems, &svy.Error{Pos: w.Pos, Msg: "walls for " + w.Station + " are given again under another name"})
				continue
			}
			out[i] = w
		}
	})
	return out, problems
}

// Outline is the plan of one traverse's passage: the stations in order,
// and the points on the left and right walls beside each one, facing from
// the first station to the last.
type Outline struct {
	Stations    []int
	Left, Right []geom.Vec3
	// Facing is the plan direction, as a unit vector, each cross section
	// was taken square to.
	Facing []geom.Vec3
}

// Polygon is the outline as one closed ring: down the left wall and back
// up the right.
func (o Outline) Polygon() []geom.Vec3 {
	out := append([]geom.Vec3(nil), o.Left...)
	for i := len(o.Right) - 1; i >= 0; i-- {
		out = append(out, o.Right[i])
	}
	return out
}

// unit is the plan direction of v, or the zero vector for a vertical leg.
func unit(v geom.Vec3) geom.Vec3 {
	h := v.HLen()
	if h < 1e-9 {
		return geom.Vec3{}
	}
	return geom.Vec3{E: v.E / h, N: v.N / h}
}

// Outlines draws every traverse with the stations where they lie. At an
// inner station the section faces half way between the leg in and the leg
// out; at an end it faces along its one leg. A vertical leg has no plan
// direction, so it takes the direction of its neighbour. Stations with no
// walls measured sit on the centre line.
func Outlines(n *network.Network, at []geom.Vec3, walls map[int]svy.Walls) []Outline {
	var out []Outline
	for _, t := range n.Traverses() {
		st := n.TraverseStations(t)
		legs := make([]geom.Vec3, len(st)-1)
		for i := range legs {
			legs[i] = unit(at[st[i+1]].Sub(at[st[i]]))
		}
		// carry a direction across vertical legs
		for i := range legs {
			if legs[i] == (geom.Vec3{}) && i > 0 {
				legs[i] = legs[i-1]
			}
		}
		for i := len(legs) - 1; i >= 0; i-- {
			if legs[i] == (geom.Vec3{}) && i < len(legs)-1 {
				legs[i] = legs[i+1]
			}
		}
		o := Outline{Stations: st}
		for k, s := range st {
			var f geom.Vec3
			switch {
			case k == 0:
				f = legs[0]
			case k == len(st)-1:
				f = legs[k-1]
			default:
				f = unit(legs[k-1].Add(legs[k]))
				if f == (geom.Vec3{}) {
					f = legs[k] // the passage turns right back on itself
				}
			}
			left := geom.Vec3{E: -f.N, N: f.E}
			w := walls[s]
			o.Facing = append(o.Facing, f)
			o.Left = append(o.Left, at[s].Add(left.Scale(w.Left)))
			o.Right = append(o.Right, at[s].Sub(left.Scale(w.Right)))
		}
		out = append(out, o)
	}
	return out
}

// Area estimates the cross section at a station as an ellipse through the
// four wall points, in square metres. It is zero unless all four were
// measured.
func Area(w svy.Walls) float64 {
	for _, h := range w.Has {
		if !h {
			return 0
		}
	}
	return math.Pi / 4 * (w.Left + w.Right) * (w.Up + w.Down)
}
