package network_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
)

func names(n *network.Network, idx []int) string {
	var s []string
	for _, i := range idx {
		s = append(s, n.Stations[i].Name)
	}
	return strings.Join(s, " ")
}

func TestSquareLoop(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 10 90 0\nc d 10.5 180 0\nd a 10 270 0\n")
	loops := n.Loops()
	if len(loops) != 1 {
		t.Fatalf("%d loops", len(loops))
	}
	l := loops[0]
	if !l.Misclosure.Near(geom.Vec3{N: -0.5}, 1e-9) && !l.Misclosure.Near(geom.Vec3{N: 0.5}, 1e-9) {
		t.Errorf("misclosure %v", l.Misclosure)
	}
	if math.Abs(l.Length-40.5) > 1e-9 {
		t.Errorf("length %v", l.Length)
	}
	if math.Abs(l.Error()-0.5/40.5*100) > 1e-9 {
		t.Errorf("error %v%%", l.Error())
	}
	if len(l.Steps) != 4 || l.Closing < 0 {
		t.Errorf("loop %+v", l)
	}
	if got := names(n, n.LoopStations(l)); len(strings.Fields(got)) != 4 {
		t.Errorf("loop stations %q", got)
	}
}

func TestLoopWalksBackToItsStart(t *testing.T) {
	// a figure of eight sharing station c, with legs written both ways
	n := build(t, `
a b 10 45 5
c b 7 300 -3
c a 8 200 1
c d 5 90 0
e d 6 10 0
e c 4 250 2
`)
	loops := n.Loops()
	if len(loops) != 2 {
		t.Fatalf("%d loops", len(loops))
	}
	for _, l := range loops {
		st := n.LoopStations(l)
		// each step must begin where the last one ended
		for i, s := range l.Steps {
			leg := n.Legs[s.Leg]
			from, to := leg.From, leg.To
			if !s.Forward {
				from, to = to, from
			}
			if from != st[i] {
				t.Errorf("step %d starts at %s, not %s", i, n.Stations[from].Name, n.Stations[st[i]].Name)
			}
			if next := st[(i+1)%len(st)]; to != next {
				t.Errorf("step %d ends at %s, not %s", i, n.Stations[to].Name, n.Stations[next].Name)
			}
		}
	}
}

func TestClosedLoopHasNoMisclosure(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 10 90 0\nc a 14.142135623730951 225 0\n")
	l := n.Loops()[0]
	if l.Misclosure.Len() > 1e-9 || l.Error() > 1e-7 {
		t.Errorf("misclosure %v", l.Misclosure)
	}
}

func TestNoLoopsInATree(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 10 90 0\nb d 5 180 0\nb - 1 0 0\nb - 1 90 0\n")
	if loops := n.Loops(); len(loops) != 0 {
		t.Errorf("loops %+v", loops)
	}
}

func TestSplaysNeverMakeLoops(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 10 90 0\nflags splay\nc a 3 0 0\n")
	if loops := n.Loops(); len(loops) != 0 {
		t.Errorf("a flagged splay closed a loop: %+v", loops)
	}
	tree := n.SpanningTree()
	if tree.InTree[2] {
		t.Error("the splay is in the tree")
	}
}

func TestStationReachedOnlyBySplay(t *testing.T) {
	n := build(t, "a b 10 0 0\nflags splay\nb w 2 90 0\nw a 3 0 0\n")
	tree := n.SpanningTree()
	w, _ := n.Lookup("w")
	if tree.Parent[w] != -1 {
		t.Errorf("w has parent leg %d", tree.Parent[w])
	}
	if loops := n.Loops(); len(loops) != 0 {
		t.Errorf("loops %+v", loops)
	}
}

func TestLoopBetweenFixes(t *testing.T) {
	n := build(t, "fix a 0 0 0\nfix c 20 0.3 0\na b 10 90 0\nb c 10 90 0\n")
	loops := n.Loops()
	if len(loops) != 1 {
		t.Fatalf("%d loops", len(loops))
	}
	l := loops[0]
	if l.Closing != -1 || l.Fixes != [2]int{0, 2} {
		t.Errorf("loop %+v", l)
	}
	if !l.Misclosure.Near(geom.Vec3{N: -0.3}, 1e-9) {
		t.Errorf("misclosure %v", l.Misclosure)
	}
	if got := names(n, n.LoopStations(l)); got != "a b c" {
		t.Errorf("stations %q", got)
	}
}

func TestLoopBetweenFixesAgainstTheLegs(t *testing.T) {
	n := build(t, "fix a 0 0 0\nfix c 20 0 0\nb a 10 270 0\nc b 10 270 0\n")
	l := n.Loops()[0]
	if got := names(n, n.LoopStations(l)); got != "a b c" {
		t.Errorf("stations %q", got)
	}
	if l.Misclosure.Len() > 1e-9 || l.Steps[0].Forward || l.Steps[1].Forward {
		t.Errorf("loop %+v", l)
	}
}

func TestFixReachedOnlyBySplay(t *testing.T) {
	n := build(t, "fix a 0 0 0\nfix w 5 0 0\na b 10 0 0\nflags splay\nb w 2 90 0\n")
	if loops := n.Loops(); len(loops) != 0 {
		t.Errorf("loops %+v", loops)
	}
}

func TestFixesInSeparatePiecesDoNotLoop(t *testing.T) {
	n := build(t, "fix a 0 0 0\nfix x 5 5 5\na b 1 0 0\nx y 1 0 0\n")
	if loops := n.Loops(); len(loops) != 0 {
		t.Errorf("loops %+v", loops)
	}
}

func TestLegToItselfIsALoop(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 3 0 0\nequate a c\n")
	loops := n.Loops()
	if len(loops) != 1 || !loops[0].Misclosure.Near(geom.Vec3{N: 13}, 1e-9) {
		t.Errorf("loops %+v", loops)
	}
}

func TestZeroLengthLoop(t *testing.T) {
	if (network.Loop{}).Error() != 0 {
		t.Error("an empty loop has an error")
	}
}
