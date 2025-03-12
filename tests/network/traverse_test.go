package network_test

import (
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
)

func traverseNames(n *network.Network) []string {
	var out []string
	for _, t := range n.Traverses() {
		out = append(out, names(n, n.TraverseStations(t)))
	}
	sort.Strings(out)
	return out
}

func TestTraversesOfAJunction(t *testing.T) {
	// a passage with a side branch at c
	n := build(t, "a b 10 0 0\nb c 10 0 0\nc d 10 0 0\nd e 10 0 0\nc x 5 90 0\nx y 5 90 0\n")
	got := strings.Join(traverseNames(n), " | ")
	if got != "a b c | c d e | c x y" {
		t.Errorf("traverses %s", got)
	}
}

func TestTraverseSums(t *testing.T) {
	n := build(t, "fix a 0 0 0\na b 10 0 0\nc b 10 270 0\nc d 3 - UP\nd e 1 0 0\nd f 1 90 0\n")
	trs := n.Traverses()
	var main network.Traverse
	for _, tr := range trs {
		if n.Stations[tr.From].Name == "a" {
			main = tr
		}
	}
	if n.Stations[main.To].Name != "d" || len(main.Steps) != 3 {
		t.Fatalf("traverse from a %+v", main)
	}
	if !main.Vector.Near(geom.Vec3{E: 10, N: 10, Z: 3}, 1e-9) {
		t.Errorf("vector %v", main.Vector)
	}
	if math.Abs(main.Length-23) > 1e-9 {
		t.Errorf("length %v", main.Length)
	}
	var cov geom.Mat3
	for _, s := range main.Steps {
		cov = cov.Add(n.Legs[s.Leg].Cov)
	}
	if cov != main.Cov {
		t.Errorf("cov %v, want the sum %v", main.Cov, cov)
	}
	if main.Steps[1].Forward {
		t.Error("the leg written c to b was walked forwards")
	}
}

func TestEveryLegInOneTraverse(t *testing.T) {
	n := build(t, `
fix a 0 0 0
a b 10 0 0
b c 10 90 0
c d 10 180 0
d a 10 270 0
b e 10 0 0
e f 10 90 0
f c 10 180 0
c - 1 0 0
`)
	count := make([]int, len(n.Legs))
	for _, tr := range n.Traverses() {
		for _, s := range tr.Steps {
			count[s.Leg]++
		}
		if !n.Nodes()[tr.From] || !n.Nodes()[tr.To] {
			t.Errorf("traverse %v does not run node to node", names(n, n.TraverseStations(tr)))
		}
	}
	for li, c := range count {
		want := 1
		if li == 7 {
			want = 0 // the splay
		}
		if c != want {
			t.Errorf("leg %d is in %d traverses", li, c)
		}
	}
	if got := strings.Join(traverseNames(n), " | "); got != "a b | a d c | b c | b e f c" {
		t.Errorf("traverses %s", got)
	}
}

func TestRingWithNoJunction(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 10 120 0\nc a 10 240 0\n")
	trs := n.Traverses()
	if len(trs) != 1 {
		t.Fatalf("traverses %+v", trs)
	}
	tr := trs[0]
	if tr.From != tr.To || len(tr.Steps) != 3 {
		t.Errorf("ring %+v", tr)
	}
	if got := names(n, n.TraverseStations(tr)); got != "a b c a" {
		t.Errorf("ring stations %q", got)
	}
}

func TestFixedStationsAreNodes(t *testing.T) {
	n := build(t, "fix b 0 0 0\na b 10 0 0\nb c 10 0 0\n")
	if got := strings.Join(traverseNames(n), " | "); got != "a b | b c" {
		t.Errorf("traverses %s", got)
	}
}

func TestLegToItselfIsItsOwnTraverse(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 3 0 0\nequate b c\n")
	got := traverseNames(n)
	if strings.Join(got, " | ") != "a b | b b" {
		t.Errorf("traverses %q", got)
	}
	ring := build(t, "a b 3 0 0\nequate a b\n")
	if trs := ring.Traverses(); len(trs) != 1 || trs[0].From != trs[0].To {
		t.Errorf("a lone leg to itself gave %+v", trs)
	}
}

func TestSplaysMakeNoTraverses(t *testing.T) {
	n := build(t, "a b 10 0 0\nb - 1 0 0\nb - 1 90 0\n")
	if got := strings.Join(traverseNames(n), " | "); got != "a b" {
		t.Errorf("traverses %s", got)
	}
}
