// Package stats measures a reduced survey the way a caving club reports
// one: how much passage, how deep, and how far across.
package stats

import (
	"math"
	"sort"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Summary is the headline figures for a survey.
type Summary struct {
	// Length is the surveyed length: the slope length of every leg that
	// is not a splay, a duplicate or on the surface.
	Length float64
	// Horizontal is the plan length of the same legs.
	Horizontal float64
	// Duplicate, Surface and Splay are the lengths left out.
	Duplicate, Surface, Splay float64
	// Legs counts the legs in Length, Splays the splay legs.
	Legs, Splays int
	Stations     int
	Fixes        int
	Loops        int
	// Highest and Lowest are the stations at the top and bottom, and
	// Depth the height between them. Splay ends are not counted.
	Highest, Lowest int
	Depth           float64
	// Extent is the greatest horizontal distance between two stations,
	// and ExtentFrom and ExtentTo the pair.
	Extent               float64
	ExtentFrom, ExtentTo int
	// Min and Max are the corners of the plan box around the stations.
	Min, Max geom.Vec3
	// Longest is the longest leg in Length, by index.
	Longest int
}

// Summarise measures the network with its stations at the given positions.
func Summarise(n *network.Network, at []geom.Vec3) Summary {
	s := Summary{Highest: -1, Lowest: -1, ExtentFrom: -1, ExtentTo: -1, Longest: -1}
	longest := -1.0
	for i, l := range n.Legs {
		f := l.Flags()
		length := l.Vector.Len()
		switch {
		case f&svy.Splay != 0:
			s.Splay += length
			s.Splays++
		case f&svy.Surface != 0:
			s.Surface += length
		case f&svy.Duplicate != 0:
			s.Duplicate += length
		default:
			s.Length += length
			s.Horizontal += l.Vector.HLen()
			s.Legs++
			if length > longest {
				longest, s.Longest = length, i
			}
		}
	}
	var real []int
	for i, st := range n.Stations {
		if st.Fixed {
			s.Fixes++
		}
		if svy.Anonymous(st.Name) {
			continue
		}
		real = append(real, i)
	}
	s.Stations = len(real)
	s.Loops = len(n.Loops())
	if len(real) == 0 {
		return s
	}
	s.Highest, s.Lowest = real[0], real[0]
	s.Min, s.Max = at[real[0]], at[real[0]]
	for _, i := range real {
		p := at[i]
		if p.Z > at[s.Highest].Z {
			s.Highest = i
		}
		if p.Z < at[s.Lowest].Z {
			s.Lowest = i
		}
		s.Min = geom.Vec3{E: math.Min(s.Min.E, p.E), N: math.Min(s.Min.N, p.N), Z: math.Min(s.Min.Z, p.Z)}
		s.Max = geom.Vec3{E: math.Max(s.Max.E, p.E), N: math.Max(s.Max.N, p.N), Z: math.Max(s.Max.Z, p.Z)}
	}
	s.Depth = at[s.Highest].Z - at[s.Lowest].Z
	s.Extent, s.ExtentFrom, s.ExtentTo = extent(real, at)
	return s
}

// extent finds the widest pair in plan. The pair must lie on the convex
// hull, so only the hull's corners are compared.
func extent(idx []int, at []geom.Vec3) (float64, int, int) {
	hull := Hull(idx, at)
	best, a, b := 0.0, idx[0], idx[0]
	for i := range hull {
		for j := i + 1; j < len(hull); j++ {
			d := at[hull[i]].Sub(at[hull[j]]).HLen()
			if d > best {
				best, a, b = d, hull[i], hull[j]
			}
		}
	}
	return best, a, b
}

// Hull returns the corners of the convex hull of the stations in plan,
// anticlockwise from the most south westerly, by Andrew's monotone chain.
// Stations on an edge are left out.
func Hull(idx []int, at []geom.Vec3) []int {
	pts := append([]int(nil), idx...)
	sort.Slice(pts, func(i, j int) bool {
		a, b := at[pts[i]], at[pts[j]]
		if a.E != b.E {
			return a.E < b.E
		}
		return a.N < b.N
	})
	// drop stations at the same place in plan
	uniq := pts[:0]
	for i, p := range pts {
		if i > 0 && at[p].E == at[pts[i-1]].E && at[p].N == at[pts[i-1]].N {
			continue
		}
		uniq = append(uniq, p)
	}
	pts = uniq
	if len(pts) < 3 {
		return pts
	}
	cross := func(o, a, b int) float64 {
		return (at[a].E-at[o].E)*(at[b].N-at[o].N) - (at[a].N-at[o].N)*(at[b].E-at[o].E)
	}
	var lower, upper []int
	for _, p := range pts {
		for len(lower) >= 2 && cross(lower[len(lower)-2], lower[len(lower)-1], p) <= 0 {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}
	for i := len(pts) - 1; i >= 0; i-- {
		p := pts[i]
		for len(upper) >= 2 && cross(upper[len(upper)-2], upper[len(upper)-1], p) <= 0 {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}
	return append(lower[:len(lower)-1], upper[:len(upper)-1]...)
}
