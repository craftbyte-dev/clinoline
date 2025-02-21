package network_test

import (
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
)

func TestPropagateFromAFix(t *testing.T) {
	n := build(t, `
fix a 1000 2000 300
a b 10 0 0
b c 5 90 0
c d 4 - DOWN
`)
	p := n.Propagate()
	want := map[string]geom.Vec3{
		"a": {E: 1000, N: 2000, Z: 300},
		"b": {E: 1000, N: 2010, Z: 300},
		"c": {E: 1005, N: 2010, Z: 300},
		"d": {E: 1005, N: 2010, Z: 296},
	}
	for name, w := range want {
		i, _ := n.Lookup(name)
		if !p.At[i].Near(w, 1e-9) {
			t.Errorf("%s at %v, want %v", name, p.At[i], w)
		}
	}
	if len(p.Floating) != 0 {
		t.Errorf("floating %v", p.Floating)
	}
	a, _ := n.Lookup("a")
	d, _ := n.Lookup("d")
	if p.Via[a] != -1 || p.Via[d] != 2 {
		t.Errorf("via %v", p.Via)
	}
	if n.Fixed() != 1 {
		t.Errorf("%d fixed", n.Fixed())
	}
}

func TestPropagateWalksLegsBackwards(t *testing.T) {
	n := build(t, "fix c 0 0 0\na b 10 0 0\nb c 10 90 0\n")
	p := n.Propagate()
	a, _ := n.Lookup("a")
	if !p.At[a].Near(geom.Vec3{E: -10, N: -10}, 1e-9) {
		t.Errorf("a at %v", p.At[a])
	}
}

func TestPropagateFloatingPieces(t *testing.T) {
	n := build(t, "a b 10 0 0\nfix x 5 5 5\nx y 1 90 0\np q 3 180 0\n")
	p := n.Propagate()
	if len(p.Floating) != 2 {
		t.Fatalf("floating %v", p.Floating)
	}
	a, _ := n.Lookup("a")
	pp, _ := n.Lookup("p")
	if p.Floating[0] != a || p.Floating[1] != pp {
		t.Errorf("floating %v", p.Floating)
	}
	q, _ := n.Lookup("q")
	if !p.At[q].Near(geom.Vec3{N: -3}, 1e-9) {
		t.Errorf("q at %v", p.At[q])
	}
	y, _ := n.Lookup("y")
	if !p.At[y].Near(geom.Vec3{E: 6, N: 5, Z: 5}, 1e-9) {
		t.Errorf("y at %v", p.At[y])
	}
}

func TestPropagateTakesTheFirstWayRoundALoop(t *testing.T) {
	// a square that does not quite close: the walk reaches d from a
	// directly, so the bad leg c d is the one left out
	n := build(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc d 10.5 180 0\na d 10 90 0\n")
	p := n.Propagate()
	d, _ := n.Lookup("d")
	c, _ := n.Lookup("c")
	if !p.At[d].Near(geom.Vec3{E: 10}, 1e-9) || !p.At[c].Near(geom.Vec3{E: 10, N: 10}, 1e-9) {
		t.Errorf("c at %v, d at %v", p.At[c], p.At[d])
	}
	if p.Via[d] != 3 {
		t.Errorf("d reached by leg %d", p.Via[d])
	}
}

func TestPropagateEveryFixHolds(t *testing.T) {
	n := build(t, "fix a 0 0 0\nfix c 100 0 0\na b 10 0 0\nb c 10 90 0\n")
	p := n.Propagate()
	c, _ := n.Lookup("c")
	if !p.At[c].Near(geom.Vec3{E: 100}, 1e-9) {
		t.Errorf("a fix was moved to %v", p.At[c])
	}
}
