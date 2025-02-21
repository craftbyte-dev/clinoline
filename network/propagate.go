package network

import "github.com/craftbyte-dev/clinoline/geom"

// Placement is a position for every station, found by walking out along
// the legs. Where the network has loops the position depends on which way
// round it was reached, which is why the loops are closed separately.
type Placement struct {
	At []geom.Vec3
	// Floating lists, for each piece of cave with no fixed station, the
	// station that was put at the origin to start it.
	Floating []int
	// Via is the leg each station was reached by, or -1 for a station the
	// walk started from.
	Via []int
}

// Propagate places every station. Each piece of cave starts from its fixed
// stations, or from its first station at the origin when it has none, and
// spreads out breadth first in leg order, so the result is the same on
// every run.
func (n *Network) Propagate() Placement {
	p := Placement{
		At:  make([]geom.Vec3, len(n.Stations)),
		Via: make([]int, len(n.Stations)),
	}
	for i := range p.Via {
		p.Via[i] = -1
	}
	adj := n.Adjacent()
	placed := make([]bool, len(n.Stations))
	for _, comp := range n.Components() {
		var queue []int
		for _, i := range comp {
			if n.Stations[i].Fixed {
				p.At[i] = n.Stations[i].Fix
				placed[i] = true
				queue = append(queue, i)
			}
		}
		if len(queue) == 0 {
			start := comp[0]
			placed[start] = true
			queue = append(queue, start)
			p.Floating = append(p.Floating, start)
		}
		for len(queue) > 0 {
			s := queue[0]
			queue = queue[1:]
			for _, li := range adj[s] {
				l := n.Legs[li]
				next, v := l.To, l.Vector
				if l.To == s {
					next, v = l.From, l.Vector.Neg()
				}
				if placed[next] {
					continue
				}
				placed[next] = true
				p.At[next] = p.At[s].Add(v)
				p.Via[next] = li
				queue = append(queue, next)
			}
		}
	}
	return p
}

// Fixed counts the fixed stations.
func (n *Network) Fixed() int {
	c := 0
	for _, s := range n.Stations {
		if s.Fixed {
			c++
		}
	}
	return c
}
