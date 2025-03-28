package adjust

import (
	"fmt"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
)

// Result is an adjusted network.
type Result struct {
	// At is the adjusted position of every station.
	At []geom.Vec3
	// Correction is, for every leg, how far the adjusted displacement
	// differs from the measured one. Splays are never corrected.
	Correction []geom.Vec3
	Traverses  []network.Traverse
	// Misclosure is, for every traverse, how far the measured legs fall
	// short of the adjusted ends.
	Misclosure []geom.Vec3
	// Floating lists the station that anchors each piece of cave with no
	// fixed station.
	Floating []int

	unknown map[int]int
	factor  *chol
	columns map[int][3][]float64
}

// Cov is the covariance block between the adjusted positions of two nodes,
// the stations traverses meet at. It is zero for a node that was held, a
// fixed station or the anchor of a floating piece, and for any station
// that is not a node.
func (r *Result) Cov(a, b int) geom.Mat3 {
	i, ok := r.unknown[a]
	j, ok2 := r.unknown[b]
	if !ok || !ok2 {
		return geom.Mat3{}
	}
	col := r.column(j)
	var m geom.Mat3
	for row := range 3 {
		for c := range 3 {
			m[row][c] = col[c][3*i+row]
		}
	}
	return m
}

// column solves for the three columns of the inverse normal matrix that
// belong to unknown j, once.
func (r *Result) column(j int) [3][]float64 {
	if c, ok := r.columns[j]; ok {
		return c
	}
	var c [3][]float64
	for k := range 3 {
		e := make([]float64, r.factor.n)
		e[3*j+k] = 1
		c[k] = r.factor.solve(e)
	}
	r.columns[j] = c
	return c
}

// Adjust solves the network. The nodes where traverses meet are placed by
// weighted least squares, each traverse weighted by the inverse of its
// summed covariance, with fixed stations held. The misclosure of each
// traverse is then shared out along it in proportion to the covariance
// built up so far, which puts most of the correction on the legs that were
// least certain. A piece of the loop network with nothing fixed in it is
// held where the plain walk from the fixes, or from the origin, put its
// first node.
func Adjust(n *network.Network) (*Result, error) {
	walk := n.Propagate()
	trs := n.Traverses()
	res := &Result{
		At:         make([]geom.Vec3, len(n.Stations)),
		Correction: make([]geom.Vec3, len(n.Legs)),
		Traverses:  trs,
		Misclosure: make([]geom.Vec3, len(trs)),
		Floating:   walk.Floating,
	}

	// group the nodes into pieces joined by traverses
	parent := map[int]int{}
	var find func(int) int
	find = func(x int) int {
		if parent[x] == x {
			return x
		}
		parent[x] = find(parent[x])
		return parent[x]
	}
	var nodes []int
	for _, t := range trs {
		for _, s := range []int{t.From, t.To} {
			if _, ok := parent[s]; !ok {
				parent[s] = s
				nodes = append(nodes, s)
			}
		}
		if a, b := find(t.From), find(t.To); a != b {
			parent[b] = a
		}
	}
	anchored := map[int]bool{}
	held := map[int]bool{}
	for _, s := range nodes {
		if n.Stations[s].Fixed {
			held[s] = true
			anchored[find(s)] = true
			res.At[s] = n.Stations[s].Fix
		}
	}
	for _, s := range nodes {
		if r := find(s); !anchored[r] {
			anchored[r] = true
			held[s] = true
			res.At[s] = walk.At[s]
		}
	}

	unknown := map[int]int{}
	for _, s := range nodes {
		if !held[s] {
			unknown[s] = len(unknown)
		}
	}
	res.unknown, res.columns = unknown, map[int][3][]float64{}
	if len(unknown) > 0 {
		f, err := solveNodes(trs, unknown, res.At)
		if err != nil {
			return nil, err
		}
		res.factor = f
	}

	placed := make([]bool, len(n.Stations))
	for _, s := range nodes {
		placed[s] = true
	}
	for ti, t := range trs {
		w, err := t.Cov.Inverse()
		if err != nil {
			return nil, fmt.Errorf("traverse from %s: %w", n.Stations[t.From].Name, err)
		}
		mis := res.At[t.To].Sub(res.At[t.From]).Sub(t.Vector)
		res.Misclosure[ti] = mis
		share := w.Apply(mis)
		at := res.At[t.From]
		var cum geom.Mat3
		for _, step := range t.Steps {
			l := n.Legs[step.Leg]
			v := l.Vector
			next := l.To
			if !step.Forward {
				v = v.Neg()
				next = l.From
			}
			cum = cum.Add(l.Cov)
			corr := l.Cov.Apply(share)
			if step.Forward {
				res.Correction[step.Leg] = corr
			} else {
				res.Correction[step.Leg] = corr.Neg()
			}
			at = at.Add(v).Add(corr)
			if !placed[next] {
				res.At[next] = at
				placed[next] = true
			}
		}
	}

	// whatever is left hangs off what has been placed: splay ends, and
	// stations only splays reach
	adj := n.Adjacent()
	var queue []int
	for i := range n.Stations {
		if placed[i] {
			queue = append(queue, i)
		}
	}
	for i := range n.Stations {
		if !placed[i] && walk.Via[i] == -1 {
			res.At[i] = walk.At[i]
			placed[i] = true
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		for _, li := range adj[s] {
			l := n.Legs[li]
			next, v := l.To, l.Vector
			if l.To == s {
				next, v = l.From, v.Neg()
			}
			if !placed[next] {
				placed[next] = true
				res.At[next] = res.At[s].Add(v)
				queue = append(queue, next)
			}
		}
	}
	return res, nil
}

// solveNodes places the unknown nodes by least squares on the traverses
// and returns the factored normal matrix.
func solveNodes(trs []network.Traverse, unknown map[int]int, at []geom.Vec3) (*chol, error) {
	m := newSym(3 * len(unknown))
	b := make([]float64, 3*len(unknown))
	addBlock := func(i, j int, w geom.Mat3, sign float64) {
		for r := range 3 {
			for c := range 3 {
				m.add(3*i+r, 3*j+c, sign*w[r][c])
			}
		}
	}
	addRHS := func(i int, v geom.Vec3) {
		b[3*i] += v.E
		b[3*i+1] += v.N
		b[3*i+2] += v.Z
	}
	for _, t := range trs {
		if t.From == t.To {
			continue
		}
		w, err := t.Cov.Inverse()
		if err != nil {
			return nil, err
		}
		i, iu := unknown[t.From]
		j, ju := unknown[t.To]
		switch {
		case iu && ju:
			addBlock(i, i, w, 1)
			addBlock(j, j, w, 1)
			addBlock(i, j, w, -1)
			addBlock(j, i, w, -1)
			addRHS(j, w.Apply(t.Vector))
			addRHS(i, w.Apply(t.Vector).Neg())
		case ju:
			addBlock(j, j, w, 1)
			addRHS(j, w.Apply(at[t.From].Add(t.Vector)))
		case iu:
			addBlock(i, i, w, 1)
			addRHS(i, w.Apply(at[t.To].Sub(t.Vector)))
		}
	}
	f, err := factor(m)
	if err != nil {
		return nil, err
	}
	x := f.solve(b)
	for s, k := range unknown {
		at[s] = geom.Vec3{E: x[3*k], N: x[3*k+1], Z: x[3*k+2]}
	}
	return f, nil
}
