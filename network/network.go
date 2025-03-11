// Package network turns a parsed survey into stations joined by reduced
// legs, which is the form every later calculation works on.
package network

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/shot"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Station is a point in the cave. Equated names all refer to one station,
// which is known by the first of them met in the file.
type Station struct {
	Name    string
	Aliases []string
	Fixed   bool
	Fix     geom.Vec3
}

// Leg is a reduced leg between two stations, by index.
type Leg struct {
	From, To int
	// Vector is the displacement from From to To.
	Vector geom.Vec3
	// Cov is the covariance of Vector.
	Cov       geom.Mat3
	Backsight shot.Backsight
	Source    *svy.Leg
}

// Flags are the source leg's flags.
func (l Leg) Flags() svy.Flags { return l.Source.Flags }

// Network is every station and leg of a survey.
type Network struct {
	Stations []Station
	Legs     []Leg
	index    map[string]int
}

// Lookup finds a station by its name or any name equated to it.
func (n *Network) Lookup(name string) (int, bool) {
	i, ok := n.index[name]
	return i, ok
}

// Build reduces every leg in the survey and joins equated stations.
func Build(root *svy.Survey) (*Network, error) {
	b := &builder{parent: map[string]string{}}
	var order []string
	note := func(name string) {
		if _, ok := b.parent[name]; !ok {
			b.parent[name] = name
			order = append(order, name)
		}
	}
	legs := root.AllLegs()
	for _, l := range legs {
		note(l.From)
		note(l.To)
	}
	var fixes []svy.Fix
	root.Walk(func(s *svy.Survey) {
		for _, e := range s.Equates {
			for _, name := range e.Stations {
				note(name)
			}
			for _, name := range e.Stations[1:] {
				b.union(e.Stations[0], name)
			}
		}
		for _, f := range s.Fixes {
			note(f.Station)
			fixes = append(fixes, f)
		}
	})

	n := &Network{index: map[string]int{}}
	byRoot := map[string]int{}
	for _, name := range order {
		r := b.find(name)
		i, ok := byRoot[r]
		if !ok {
			i = len(n.Stations)
			byRoot[r] = i
			n.Stations = append(n.Stations, Station{Name: name})
		} else {
			n.Stations[i].Aliases = append(n.Stations[i].Aliases, name)
		}
		n.index[name] = i
	}

	fixedAt := map[int]svy.Fix{}
	for _, f := range fixes {
		i := n.index[f.Station]
		if prev, ok := fixedAt[i]; ok {
			if prev.At != f.At {
				return nil, &svy.Error{Pos: f.Pos, Msg: fmt.Sprintf("%s is already fixed elsewhere at %d:%d", f.Station, prev.Pos.Line, prev.Pos.Col)}
			}
			continue
		}
		fixedAt[i] = f
		n.Stations[i].Fixed = true
		n.Stations[i].Fix = f.At
	}

	for _, l := range legs {
		r, err := l.Reduce()
		if err != nil {
			return nil, &svy.Error{Pos: l.Pos, Msg: err.Error()}
		}
		n.Legs = append(n.Legs, Leg{From: n.index[l.From], To: n.index[l.To], Vector: r.Vector, Cov: r.Cov, Backsight: r.Backsight, Source: l})
	}
	return n, nil
}

type builder struct {
	parent map[string]string
}

func (b *builder) find(x string) string {
	for b.parent[x] != x {
		b.parent[x] = b.parent[b.parent[x]]
		x = b.parent[x]
	}
	return x
}

func (b *builder) union(x, y string) {
	rx, ry := b.find(x), b.find(y)
	if rx != ry {
		b.parent[ry] = rx
	}
}

// Components splits the stations into the pieces of cave that legs join,
// each piece sorted by station index and the pieces ordered by their
// first station.
func (n *Network) Components() [][]int {
	parent := make([]int, len(n.Stations))
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	for _, l := range n.Legs {
		a, b := find(l.From), find(l.To)
		if a != b {
			parent[max(a, b)] = min(a, b)
		}
	}
	groups := map[int][]int{}
	for i := range n.Stations {
		r := find(i)
		groups[r] = append(groups[r], i)
	}
	out := make([][]int, 0, len(groups))
	for _, g := range groups {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

// Adjacent lists, for every station, the indices of the legs that touch it.
func (n *Network) Adjacent() [][]int {
	adj := make([][]int, len(n.Stations))
	for i, l := range n.Legs {
		adj[l.From] = append(adj[l.From], i)
		if l.To != l.From {
			adj[l.To] = append(adj[l.To], i)
		}
	}
	return adj
}
