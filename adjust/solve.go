// Package adjust closes the loops of a survey network by least squares,
// so every station gets one position that the legs agree on as well as
// their errors allow.
package adjust

import (
	"container/heap"
	"errors"
	"slices"

	"github.com/craftbyte-dev/clinoline/geom"
)

// ErrNotPositive is returned when the normal equations are not positive
// definite, which means part of the network is not tied to anything.
var ErrNotPositive = errors.New("the network cannot be solved: part of it is not tied down")

// system is the normal equations in 3 by 3 blocks, one block row per
// unknown node. A cave network is nearly a tree, so each node meets only
// a few others and almost every block is zero; only the ones that are
// not are kept.
type system struct {
	diag []geom.Mat3
	off  []map[int]geom.Mat3 // off[i][j] is the block in row i, column j
	rhs  []geom.Vec3
}

func newSystem(n int) *system {
	s := &system{diag: make([]geom.Mat3, n), off: make([]map[int]geom.Mat3, n), rhs: make([]geom.Vec3, n)}
	for i := range s.off {
		s.off[i] = map[int]geom.Mat3{}
	}
	return s
}

// link adds w to the blocks joining i and j, both ways.
func (s *system) link(i, j int, w geom.Mat3) {
	s.off[i][j] = s.off[i][j].Add(w)
	s.off[j][i] = s.off[j][i].Add(w.Transpose())
}

// step is one node's elimination, kept for the back substitution and for
// the covariances.
type step struct {
	k     int
	inv   geom.Mat3 // the inverse of the node's block when it was taken out
	nbrs  []int     // the nodes it still met, in order
	links []geom.Mat3
	rhs   geom.Vec3
}

// factored is the system after elimination.
type factored struct {
	steps []step
	x     []geom.Vec3
	cov   map[[2]int]geom.Mat3
}

// degreeHeap orders nodes by how many others they meet, fewest first,
// with the node index breaking ties so the order never varies.
type degreeHeap [][2]int

func (h degreeHeap) Len() int { return len(h) }
func (h degreeHeap) Less(a, b int) bool {
	if h[a][0] != h[b][0] {
		return h[a][0] < h[b][0]
	}
	return h[a][1] < h[b][1]
}
func (h degreeHeap) Swap(a, b int) { h[a], h[b] = h[b], h[a] }
func (h *degreeHeap) Push(x any)   { *h = append(*h, x.([2]int)) }
func (h *degreeHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func sortedKeys(m map[int]geom.Mat3) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// solve eliminates the nodes one at a time, always the one meeting the
// fewest others next, which keeps the fill small on a cave's sparse
// network. Each elimination joins the node's neighbours to one another,
// exactly as block Gaussian elimination does, and the solution comes from
// substituting back in the reverse order.
func (s *system) solve() (*factored, error) {
	n := len(s.diag)
	h := &degreeHeap{}
	for i := range n {
		heap.Push(h, [2]int{len(s.off[i]), i})
	}
	done := make([]bool, n)
	f := &factored{}
	for h.Len() > 0 {
		top := heap.Pop(h).([2]int)
		k := top[1]
		if done[k] || top[0] != len(s.off[k]) {
			continue // a stale entry: the degree has changed since
		}
		inv, err := s.diag[k].Inverse()
		if err != nil || !positive(s.diag[k]) {
			return nil, ErrNotPositive
		}
		nbrs := sortedKeys(s.off[k])
		st := step{k: k, inv: inv, nbrs: nbrs, rhs: s.rhs[k]}
		gains := make([]geom.Mat3, len(nbrs))
		for a, i := range nbrs {
			st.links = append(st.links, s.off[k][i])
			gains[a] = s.off[i][k].Mul(inv)
		}
		for a, i := range nbrs {
			s.rhs[i] = s.rhs[i].Sub(gains[a].Apply(s.rhs[k]))
			s.diag[i] = s.diag[i].Sub(gains[a].Mul(s.off[k][i]))
			delete(s.off[i], k)
			for _, j := range nbrs[a+1:] {
				w := gains[a].Mul(s.off[k][j])
				s.off[i][j] = s.off[i][j].Sub(w)
				s.off[j][i] = s.off[j][i].Sub(w.Transpose())
			}
		}
		for _, i := range nbrs {
			heap.Push(h, [2]int{len(s.off[i]), i})
		}
		s.off[k] = nil
		done[k] = true
		f.steps = append(f.steps, st)
	}
	f.x = make([]geom.Vec3, n)
	for i := len(f.steps) - 1; i >= 0; i-- {
		st := f.steps[i]
		r := st.rhs
		for a, j := range st.nbrs {
			r = r.Sub(st.links[a].Apply(f.x[j]))
		}
		f.x[st.k] = st.inv.Apply(r)
	}
	return f, nil
}

// positive checks a block's leading minors, which is what makes it
// positive definite.
func positive(m geom.Mat3) bool {
	return m[0][0] > 0 && m[0][0]*m[1][1]-m[0][1]*m[1][0] > 0 && m.Det() > 0
}

// block reads a covariance block, turning it round when only the other
// way is kept.
func (f *factored) block(i, j int) geom.Mat3 {
	if i <= j {
		return f.cov[[2]int{i, j}]
	}
	return f.cov[[2]int{j, i}].Transpose()
}

// covariances works out the blocks of the inverse normal matrix that the
// elimination touched: every node with itself and with each node it met.
// Going back through the eliminations, each node's blocks follow from
// those of the nodes it met, which were all eliminated after it and so
// are already known.
func (f *factored) covariances() {
	f.cov = map[[2]int]geom.Mat3{}
	for i := len(f.steps) - 1; i >= 0; i-- {
		st := f.steps[i]
		// gain[a] is the block of the node's neighbour a times the
		// inverse of its own block
		gains := make([]geom.Mat3, len(st.nbrs))
		for a := range st.nbrs {
			gains[a] = st.links[a].Transpose().Mul(st.inv)
		}
		cross := make([]geom.Mat3, len(st.nbrs))
		for a, j := range st.nbrs {
			var z geom.Mat3
			for b, i := range st.nbrs {
				z = z.Sub(f.block(j, i).Mul(gains[b]))
			}
			cross[a] = z
		}
		self := st.inv
		for a := range st.nbrs {
			self = self.Sub(gains[a].Transpose().Mul(cross[a]))
		}
		f.cov[[2]int{st.k, st.k}] = self
		for a, j := range st.nbrs {
			if st.k < j {
				f.cov[[2]int{st.k, j}] = cross[a].Transpose()
			} else {
				f.cov[[2]int{j, st.k}] = cross[a]
			}
		}
	}
}
