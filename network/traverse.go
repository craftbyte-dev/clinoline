package network

import "github.com/craftbyte-dev/clinoline/geom"

// Traverse is an unbranched run of legs between two nodes. A node is a
// station where passages meet or end, or a fixed station, so the stations
// inside a traverse each have exactly two legs.
type Traverse struct {
	From, To int
	Steps    []Step
	// Vector and Cov are the summed displacement and covariance.
	Vector geom.Vec3
	Cov    geom.Mat3
	Length float64
}

// TraverseStations lists the stations of the traverse from From to To inclusive.
func (n *Network) TraverseStations(t Traverse) []int {
	out := []int{t.From}
	for _, s := range t.Steps {
		l := n.Legs[s.Leg]
		if s.Forward {
			out = append(out, l.To)
		} else {
			out = append(out, l.From)
		}
	}
	return out
}

// Nodes marks the stations traverses start and end at.
func (n *Network) Nodes() []bool {
	degree := make([]int, len(n.Stations))
	for _, l := range n.Legs {
		if !loopLeg(l) {
			continue
		}
		degree[l.From]++
		degree[l.To]++
	}
	node := make([]bool, len(n.Stations))
	for i, d := range degree {
		node[i] = d != 2 || n.Stations[i].Fixed
	}
	return node
}

// Traverses splits every leg that takes part in loops into traverses. A
// ring of passage with no junction on it is opened at its first station.
// Each leg belongs to exactly one traverse.
func (n *Network) Traverses() []Traverse {
	node := n.Nodes()
	adj := n.Adjacent()
	used := make([]bool, len(n.Legs))
	var out []Traverse
	walk := func(start, first int) Traverse {
		t := Traverse{From: start}
		at, li := start, first
		for li >= 0 {
			used[li] = true
			l := n.Legs[li]
			fwd := l.From == at
			next := l.To
			if !fwd {
				next = l.From
			}
			if l.From == l.To {
				fwd, next = true, at
			}
			t.Steps = append(t.Steps, Step{Leg: li, Forward: fwd})
			if fwd {
				t.Vector = t.Vector.Add(l.Vector)
			} else {
				t.Vector = t.Vector.Sub(l.Vector)
			}
			t.Cov = t.Cov.Add(l.Cov)
			t.Length += l.Vector.Len()
			at = next
			if node[at] {
				break
			}
			li = -1
			for _, cand := range adj[at] {
				if !used[cand] && loopLeg(n.Legs[cand]) {
					li = cand
					break
				}
			}
		}
		t.To = at
		return t
	}
	for s := range n.Stations {
		if !node[s] {
			continue
		}
		for _, li := range adj[s] {
			if !used[li] && loopLeg(n.Legs[li]) {
				out = append(out, walk(s, li))
			}
		}
	}
	// rings with no node on them
	for li, l := range n.Legs {
		if !used[li] && loopLeg(l) {
			node[l.From] = true
			out = append(out, walk(l.From, li))
		}
	}
	return out
}
