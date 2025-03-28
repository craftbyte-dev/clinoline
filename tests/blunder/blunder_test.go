package blunder_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/blunder"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

func find(t *testing.T, src string) (*network.Network, []blunder.Suspect) {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := blunder.Find(n)
	if err != nil {
		t.Fatal(err)
	}
	return n, s
}

// theta joins a and b three ways, climbing 5 m. Each way is two legs
// through a middle station, so each is its own traverse. The leg given
// replaces the second leg of the way through q, which is right written as
// "q b 11.1803399 0 26.5650512".
func theta(bad string) string {
	return `
fix a 0 0 0
a p 10 0 0
p b 11.1803399 90 26.5650512
a q 10 90 0
` + bad + `
a r 7.0710678 45 0
r b 8.6602540 45 35.2643897
`
}

func top(t *testing.T, n *network.Network, s []blunder.Suspect) blunder.Guess {
	t.Helper()
	if len(s) < 2 {
		t.Fatalf("suspects %+v", s)
	}
	st := n.TraverseStations(s[0].Traverse)
	var names []string
	for _, i := range st {
		names = append(names, n.Stations[i].Name)
	}
	if got := strings.Join(names, " "); got != "a q b" && got != "b q a" {
		t.Fatalf("worst traverse %q, scores %v %v", got, s[0].Score, s[1].Score)
	}
	if !(s[0].Score > 1.4*s[1].Score) || s[0].Score < 10 {
		t.Errorf("the bad traverse scores %v against %v", s[0].Score, s[1].Score)
	}
	return s[0].Guesses[0]
}

func TestCleanNetworkScoresLow(t *testing.T) {
	_, s := find(t, theta("q b 11.1803399 0 26.5650512"))
	if len(s) != 3 {
		t.Fatalf("%d suspects", len(s))
	}
	for _, x := range s {
		if x.Score > 1e-3 || x.Guesses[0].Kind != blunder.Unexplained {
			t.Errorf("clean traverse scored %v with %v", x.Score, x.Guesses[0].Kind)
		}
	}
}

func TestCompassReadFromTheWrongEnd(t *testing.T) {
	n, s := find(t, theta("q b 11.1803399 180 26.5650512"))
	g := top(t, n, s)
	if g.Kind != blunder.CompassReversed || g.Left > 0.01 || g.Leg != 3 {
		t.Errorf("guess %+v", g)
	}
	if math.Abs(s[0].Gap.Len()-20) > 0.01 {
		t.Errorf("gap %v", s[0].Gap)
	}
}

func TestClinoSign(t *testing.T) {
	n, s := find(t, theta("q b 11.1803399 0 -26.5650512"))
	if g := top(t, n, s); g.Kind != blunder.ClinoSign || g.Left > 0.01 {
		t.Errorf("guess %+v", g)
	}
}

func TestStationsSwapped(t *testing.T) {
	n, s := find(t, theta("b q 11.1803399 0 26.5650512"))
	if g := top(t, n, s); g.Kind != blunder.StationsSwapped || g.Left > 0.01 {
		t.Errorf("guess %+v", g)
	}
}

func TestTapeMisread(t *testing.T) {
	n, s := find(t, theta("q b 20.1803399 0 26.5650512"))
	g := top(t, n, s)
	if g.Kind != blunder.TapeMisread || math.Abs(g.By+9) > 0.01 || g.Left > 0.01 {
		t.Errorf("guess %+v", g)
	}
}

func TestCompassMisread(t *testing.T) {
	n, s := find(t, theta("q b 11.1803399 30 26.5650512"))
	g := top(t, n, s)
	if g.Kind != blunder.CompassMisread || math.Abs(g.By+30) > 0.01 || g.Left > 0.01 {
		t.Errorf("guess %+v", g)
	}
}

func TestOtherLegsOfTheBadTraverseAreUnexplained(t *testing.T) {
	_, s := find(t, theta("q b 11.1803399 180 26.5650512"))
	last := s[0].Guesses[len(s[0].Guesses)-1]
	if last.Leg != 2 || last.Kind != blunder.Unexplained {
		t.Errorf("the good leg a q was blamed: %+v", last)
	}
}

func TestATreeHasNothingToJudge(t *testing.T) {
	_, s := find(t, "a b 10 0 0\nb c 10 90 0\nb d 4 0 0\n")
	if len(s) != 0 {
		t.Errorf("suspects %+v", s)
	}
}

func TestRingIsJudgedAsAWhole(t *testing.T) {
	n, s := find(t, "a b 10 0 0\nb c 10 90 0\nc d 10 180 0\nd a 10 90 0\n")
	if len(s) != 1 {
		t.Fatalf("%d suspects", len(s))
	}
	// in a single loop either of the east legs could be the reversed one
	g := s[0].Guesses[0]
	leg := n.Legs[g.Leg]
	if g.Kind != blunder.CompassReversed || g.Left > 1e-6 || math.Abs(leg.Vector.Bearing()-90) > 1e-6 {
		t.Errorf("guess %+v", g)
	}
}

func TestKindNames(t *testing.T) {
	if blunder.TapeMisread.String() != "tape misread" || blunder.Unexplained.String() != "unexplained" {
		t.Error("kind names")
	}
}
