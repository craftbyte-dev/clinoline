package network

import (
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Step is one leg of a loop, walked forwards or backwards.
type Step struct {
	Leg     int
	Forward bool
}

// Loop is an independent closed circuit in the network. Walking its steps
// in order should bring you back where you started, and the misclosure is
// how far short or past that point the readings put you.
type Loop struct {
	Steps []Step
	// Closing is the leg that is not part of the spanning tree and so
	// makes the loop, or -1 for a loop between two fixed stations.
	Closing int
	// Fixes holds the two stations of a loop between fixes.
	Fixes      [2]int
	Misclosure geom.Vec3
	// Length is the sum of the slope lengths of the legs.
	Length float64
}

// Error is the misclosure as a percentage of the loop's length, the usual
// figure of merit for a loop.
func (l Loop) Error() float64 {
	if l.Length == 0 {
		return 0
	}
	return l.Misclosure.Len() / l.Length * 100
}

// Tree is a spanning forest of the network, with splays left out.
type Tree struct {
	Parent []int // the leg to the parent, or -1 at a root
	Depth  []int
	InTree []bool // by leg
	up     []int  // the parent station
}

// loopLeg reports whether a leg takes part in loops. Splays never do.
func loopLeg(l Leg) bool { return l.Flags()&svy.Splay == 0 }

// SpanningTree grows a forest breadth first from each piece's first fixed
// station, or its first station when nothing is fixed.
func (n *Network) SpanningTree() Tree {
	t := Tree{
		Parent: make([]int, len(n.Stations)),
		Depth:  make([]int, len(n.Stations)),
		up:     make([]int, len(n.Stations)),
		InTree: make([]bool, len(n.Legs)),
	}
	adj := n.Adjacent()
	seen := make([]bool, len(n.Stations))
	for _, comp := range n.Components() {
		start := comp[0]
		for _, i := range comp {
			if n.Stations[i].Fixed {
				start = i
				break
			}
		}
		t.Parent[start], t.up[start] = -1, -1
		seen[start] = true
		queue := []int{start}
		for len(queue) > 0 {
			s := queue[0]
			queue = queue[1:]
			for _, li := range adj[s] {
				l := n.Legs[li]
				if !loopLeg(l) {
					continue
				}
				next := l.To
				if next == s {
					next = l.From
				}
				if seen[next] {
					continue
				}
				seen[next] = true
				t.Parent[next], t.up[next], t.Depth[next] = li, s, t.Depth[s]+1
				t.InTree[li] = true
				queue = append(queue, next)
			}
		}
		// stations reached only by splays hang off the tree on their own
		for _, i := range comp {
			if !seen[i] {
				seen[i] = true
				t.Parent[i], t.up[i] = -1, -1
			}
		}
	}
	return t
}

// path is the steps from a to b through the tree, or nil and false when
// they are in different trees.
func (n *Network) path(t Tree, a, b int) ([]Step, bool) {
	var fromA, fromB []Step
	for a != b {
		if t.Depth[a] >= t.Depth[b] && t.Parent[a] != -1 {
			li := t.Parent[a]
			fromA = append(fromA, Step{Leg: li, Forward: n.Legs[li].From == a})
			a = t.up[a]
		} else if t.Parent[b] != -1 {
			li := t.Parent[b]
			fromB = append(fromB, Step{Leg: li, Forward: n.Legs[li].To == b})
			b = t.up[b]
		} else {
			return nil, false
		}
	}
	for i := len(fromB) - 1; i >= 0; i-- {
		fromA = append(fromA, fromB[i])
	}
	return fromA, true
}

func (n *Network) sum(steps []Step) (geom.Vec3, float64) {
	var v geom.Vec3
	var length float64
	for _, s := range steps {
		l := n.Legs[s.Leg]
		if s.Forward {
			v = v.Add(l.Vector)
		} else {
			v = v.Sub(l.Vector)
		}
		length += l.Vector.Len()
	}
	return v, length
}

// Loops finds an independent set of loops: one for every leg outside the
// spanning tree, and one for every fixed station beyond the first in each
// piece of cave, closed against the first.
func (n *Network) Loops() []Loop {
	t := n.SpanningTree()
	var out []Loop
	for li, l := range n.Legs {
		if t.InTree[li] || !loopLeg(l) {
			continue
		}
		steps := []Step{{Leg: li, Forward: true}}
		back, _ := n.path(t, l.To, l.From)
		steps = append(steps, back...)
		v, length := n.sum(steps)
		out = append(out, Loop{Steps: steps, Closing: li, Fixes: [2]int{-1, -1}, Misclosure: v, Length: length})
	}
	for _, comp := range n.Components() {
		first := -1
		for _, i := range comp {
			if !n.Stations[i].Fixed {
				continue
			}
			if first == -1 {
				first = i
				continue
			}
			steps, ok := n.path(t, first, i)
			if !ok {
				continue
			}
			v, length := n.sum(steps)
			want := n.Stations[i].Fix.Sub(n.Stations[first].Fix)
			out = append(out, Loop{Steps: steps, Closing: -1, Fixes: [2]int{first, i}, Misclosure: v.Sub(want), Length: length})
		}
	}
	return out
}

// LoopStations lists the stations a loop passes through, starting where its
// first step starts.
func (n *Network) LoopStations(l Loop) []int {
	var out []int
	for _, s := range l.Steps {
		leg := n.Legs[s.Leg]
		if s.Forward {
			out = append(out, leg.From)
		} else {
			out = append(out, leg.To)
		}
	}
	if l.Closing == -1 && len(l.Steps) > 0 {
		last := l.Steps[len(l.Steps)-1]
		leg := n.Legs[last.Leg]
		if last.Forward {
			out = append(out, leg.To)
		} else {
			out = append(out, leg.From)
		}
	}
	return out
}
