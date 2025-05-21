package adjust_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

func build(t *testing.T, src string) *network.Network {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func solve(t *testing.T, src string) (*network.Network, *adjust.Result) {
	t.Helper()
	n := build(t, src)
	r, err := adjust.Adjust(n)
	if err != nil {
		t.Fatal(err)
	}
	return n, r
}

func at(t *testing.T, n *network.Network, r *adjust.Result, name string) geom.Vec3 {
	t.Helper()
	i, ok := n.Lookup(name)
	if !ok {
		t.Fatalf("no station %s", name)
	}
	return r.At[i]
}

func TestATreeIsLeftAlone(t *testing.T) {
	src := "fix a 10 20 30\na b 10 30 -5\nb c 7 120 3\nb d 4 250 0\nd - 1 0 0\n"
	n, r := solve(t, src)
	walk := n.Propagate()
	for i := range n.Stations {
		if !r.At[i].Near(walk.At[i], 1e-9) {
			t.Errorf("%s moved from %v to %v", n.Stations[i].Name, walk.At[i], r.At[i])
		}
	}
	for li, c := range r.Correction {
		if c.Len() > 1e-12 {
			t.Errorf("leg %d corrected by %v", li, c)
		}
	}
}

func TestSquareCloses(t *testing.T) {
	n, r := solve(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc d 10.5 180 0\nd a 10 270 0\n")
	if got := at(t, n, r, "a"); got != (geom.Vec3{}) {
		t.Errorf("the fix moved to %v", got)
	}
	// every adjusted leg must now agree with the adjusted stations
	for li, l := range n.Legs {
		want := r.At[l.To].Sub(r.At[l.From])
		if got := l.Vector.Add(r.Correction[li]); !got.Near(want, 1e-9) {
			t.Errorf("leg %d adjusted to %v but stations differ by %v", li, got, want)
		}
	}
	// the north legs were walked one way and the south leg the other, so
	// the corrections cancel the half metre between them
	if !n.Loops()[0].Misclosure.Add(loopCorrection(n, r)).Near(geom.Vec3{}, 1e-9) {
		t.Errorf("the loop still misses by %v", n.Loops()[0].Misclosure.Add(loopCorrection(n, r)))
	}
}

// consistent checks that every leg, once corrected, runs exactly between
// its adjusted stations.
func consistent(t *testing.T, n *network.Network, r *adjust.Result) {
	t.Helper()
	for li, l := range n.Legs {
		want := r.At[l.To].Sub(r.At[l.From])
		if got := l.Vector.Add(r.Correction[li]); !got.Near(want, 1e-9) {
			t.Errorf("leg %d adjusted to %v but stations differ by %v", li, got, want)
		}
	}
}

func TestLegsWrittenBothWaysAndIntoFixes(t *testing.T) {
	n, r := solve(t, `
fix a 0 0 0
fix f 20 0 0
a x 10 90 0
f x 10.2 270 0
y x 5 180 0
z y 5 0 0
z x 7 135 0
x q 2 0 0
equate x q
`)
	consistent(t, n, r)
	if got := at(t, n, r, "f"); got != (geom.Vec3{E: 20}) {
		t.Errorf("f moved to %v", got)
	}
	x := at(t, n, r, "x")
	if !(x.E > 9.8 && x.E < 10) {
		t.Errorf("x at %v", x)
	}
	n, r = solve(t, "fix a 0 0 0\nfix f 20 0 0\na x 10 90 0\nx f 10.2 90 0\nx y 5 0 0\n")
	consistent(t, n, r)
	if x := at(t, n, r, "x"); !(x.E > 9.8 && x.E < 10) {
		t.Errorf("x at %v", x)
	}
}

// loopCorrection sums the corrections around the network's first loop.
func loopCorrection(n *network.Network, r *adjust.Result) geom.Vec3 {
	var v geom.Vec3
	for _, s := range n.Loops()[0].Steps {
		if s.Forward {
			v = v.Add(r.Correction[s.Leg])
		} else {
			v = v.Sub(r.Correction[s.Leg])
		}
	}
	return v
}

func TestCorrectionGoesWhereTheLegsAreWeakest(t *testing.T) {
	// the loop misses north to south; legs running north and south are
	// held by the tape, legs running east and west only by the compass,
	// so nearly all the half metre goes on the east and west legs
	n, r := solve(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc d 10.5 180 0\nd a 10 270 0\n")
	ns := r.Correction[0].Len() + r.Correction[2].Len()
	ew := r.Correction[1].Len() + r.Correction[3].Len()
	if !(ew > 10*ns) {
		t.Errorf("east and west legs took %v, north and south %v", ew, ns)
	}
	if b := at(t, n, r, "b"); !(b.N > 10 && b.N < 10.05) {
		t.Errorf("b at %v", b)
	}
}

func TestNodesSatisfyTheNormalEquations(t *testing.T) {
	// three different ways from a to b, and a spur to c
	n, r := solve(t, `
fix a 0 0 0
a b 10 359 0
a b 10.2 1 1
a x 5 30 0
x b 5.5 330 -1
b c 4 90 0
`)
	b, _ := n.Lookup("b")
	a, _ := n.Lookup("a")
	var grad geom.Vec3
	for _, tr := range r.Traverses {
		if tr.From == tr.To || (tr.From != b && tr.To != b) || (tr.From != a && tr.To != a) {
			continue
		}
		w, err := tr.Cov.Inverse()
		if err != nil {
			t.Fatal(err)
		}
		res := r.At[tr.To].Sub(r.At[tr.From]).Sub(tr.Vector)
		if tr.To == b {
			grad = grad.Add(w.Apply(res))
		} else {
			grad = grad.Sub(w.Apply(res))
		}
	}
	if grad.Len() > 1e-6 {
		t.Errorf("the weighted residuals at b do not balance: %v", grad)
	}
	c := at(t, n, r, "c")
	if !c.Sub(r.At[b]).Near(geom.Vec3{E: 4}, 1e-9) {
		t.Errorf("the spur to c was moved: %v", c.Sub(r.At[b]))
	}
}

func TestTwoFixesShareTheMisclosure(t *testing.T) {
	n, r := solve(t, "fix a 0 0 0\nfix c 20.4 0 0\na b 10 90 0\nb c 10 90 0\n")
	if got := at(t, n, r, "c"); got != (geom.Vec3{E: 20.4}) {
		t.Errorf("c moved to %v", got)
	}
	if b := at(t, n, r, "b"); !b.Near(geom.Vec3{E: 10.2}, 1e-9) {
		t.Errorf("b at %v", b)
	}
	if len(r.Misclosure) != 1 || !r.Misclosure[0].Near(geom.Vec3{E: 0.4}, 1e-9) {
		t.Errorf("misclosure %v", r.Misclosure)
	}
}

func TestFloatingNetworkStartsAtItsFirstStation(t *testing.T) {
	n, r := solve(t, "a b 10 0 0\nb c 10 90 0\nc a 14 225 0\n")
	if got := at(t, n, r, "a"); got != (geom.Vec3{}) {
		t.Errorf("a at %v", got)
	}
	if len(r.Floating) != 1 || n.Stations[r.Floating[0]].Name != "a" {
		t.Errorf("floating %v", r.Floating)
	}
}

func TestSplaysHangOffAdjustedStations(t *testing.T) {
	n, r := solve(t, "fix a 0 0 0\nfix c 20.4 0 0\na b 10 90 0\nb c 10 90 0\nb - 2 0 0\nflags splay\nb w 3 180 0\nw f 1 90 0\nfix f 99 99 99\n")
	b := at(t, n, r, "b")
	if s := at(t, n, r, "~1"); !s.Near(b.Add(geom.Vec3{N: 2}), 1e-9) {
		t.Errorf("splay end at %v, b at %v", s, b)
	}
	if w := at(t, n, r, "w"); !w.Near(b.Add(geom.Vec3{N: -3}), 1e-9) {
		t.Errorf("w at %v", w)
	}
	if f := at(t, n, r, "f"); f != (geom.Vec3{E: 99, N: 99, Z: 99}) {
		t.Errorf("a fix reached only by splays moved to %v", f)
	}
}

func TestLonelyStations(t *testing.T) {
	n, r := solve(t, "fix z 1 2 3\na b 1 0 0\n")
	if got := at(t, n, r, "z"); got != (geom.Vec3{E: 1, N: 2, Z: 3}) {
		t.Errorf("z at %v", got)
	}
	if got := at(t, n, r, "b"); !got.Near(geom.Vec3{N: 1}, 1e-9) {
		t.Errorf("b at %v", got)
	}
}

func TestRingOnAFloatingNetwork(t *testing.T) {
	n, r := solve(t, "a b 10 0 0\nb c 10 120 0\nc a 10.3 240 0\n")
	consistent(t, n, r)
}

func TestNodeCovariance(t *testing.T) {
	// b is held by two routes, so it is better known than either alone
	n, r := solve(t, "fix a 0 0 0\na p 10 0 0\np b 10 90 0\na q 10 90 0\nq b 10 0 0\nb c 3 0 0\n")
	a, _ := n.Lookup("a")
	b, _ := n.Lookup("b")
	c, _ := n.Lookup("c")
	if got := r.Cov(a, a); got != (geom.Mat3{}) {
		t.Errorf("the fix has covariance %v", got)
	}
	q := r.Cov(b, b)
	// the end of the spur carries b's uncertainty and its own leg's
	if got := r.Cov(c, c); !(got.Trace() > q.Trace()) {
		t.Errorf("the spur end has variance %v, b %v", got.Trace(), q.Trace())
	}
	p, _ := n.Lookup("p")
	if got := r.Cov(p, b); got != (geom.Mat3{}) {
		t.Errorf("a station inside a traverse has covariance %v", got)
	}
	one := r.Traverses[0].Cov
	if !(q.Trace() > 0 && q.Trace() < one.Trace()) {
		t.Errorf("b has variance %v, one route alone %v", q.Trace(), one.Trace())
	}
	if math.Abs(q[0][1]-q[1][0]) > 1e-15 || q != r.Cov(b, b) {
		t.Errorf("covariance %v", q)
	}
}

func TestBacksightedLegsTakeLessCorrection(t *testing.T) {
	// two east legs in a loop that misses north to south; the one read
	// from both ends is the better known, so it takes less of the error
	src := `
fix a 0 0 0
a b 10 0 0
b c 10 90/270 0/0
c d 10.5 180 0
d a 10 270 0
`
	_, r := solve(t, src)
	backed, plain := r.Correction[1].Len(), r.Correction[3].Len()
	if !(backed < plain*0.7) {
		t.Errorf("the backsighted leg took %v, the plain one %v", backed, plain)
	}
	// between them the east legs take nearly all of the half metre
	if total := backed + plain; total < 0.45 || total > 0.5 {
		t.Errorf("the east legs took %v of the 0.5 m", total)
	}
	// with the clino alone read back the compass is no better known, so
	// the north to south correction is shared evenly again
	_, r = solve(t, strings.Replace(src, "90/270 0/0", "90 0/0", 1))
	if a, b := r.Correction[1].Len(), r.Correction[3].Len(); math.Abs(a-b) > 1e-6 {
		t.Errorf("a clino backsight changed the sideways weight: %v against %v", a, b)
	}
}
