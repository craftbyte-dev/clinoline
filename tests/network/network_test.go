package network_test

import (
	"errors"
	"strings"
	"testing"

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

func TestBuildStationsAndLegs(t *testing.T) {
	n := build(t, "a b 10 0 0\nb c 5 90 0\n")
	if len(n.Stations) != 3 || len(n.Legs) != 2 {
		t.Fatalf("%d stations, %d legs", len(n.Stations), len(n.Legs))
	}
	for i, want := range []string{"a", "b", "c"} {
		if n.Stations[i].Name != want {
			t.Errorf("station %d is %s", i, n.Stations[i].Name)
		}
	}
	if l := n.Legs[1]; l.From != 1 || l.To != 2 || !l.Vector.Near(geom.Vec3{E: 5}, 1e-9) || l.Source.Pos.Line != 2 {
		t.Errorf("second leg %+v", l)
	}
	if n.Legs[0].Flags() != 0 {
		t.Errorf("flags %v", n.Legs[0].Flags())
	}
}

func TestEquatesJoinStations(t *testing.T) {
	n := build(t, `
survey upper
  1 2 5 0 0
end
survey lower
  1 2 5 90 0
end
equate upper.2 lower.1
`)
	if len(n.Stations) != 3 {
		t.Fatalf("%d stations: %+v", len(n.Stations), n.Stations)
	}
	i, ok := n.Lookup("lower.1")
	j, _ := n.Lookup("upper.2")
	if !ok || i != j {
		t.Errorf("lower.1 is %d and upper.2 is %d", i, j)
	}
	s := n.Stations[i]
	if s.Name != "upper.2" || strings.Join(s.Aliases, ",") != "lower.1" {
		t.Errorf("joined station %+v", s)
	}
	if _, ok := n.Lookup("nowhere"); ok {
		t.Error("found a station that is not there")
	}
}

func TestEquateChains(t *testing.T) {
	n := build(t, "a b 1 0 0\nc d 1 0 0\ne f 1 0 0\nequate b c\nequate d e\nequate f a\n")
	if len(n.Stations) != 3 {
		t.Errorf("%d stations", len(n.Stations))
	}
	if len(n.Components()) != 1 {
		t.Errorf("%d components", len(n.Components()))
	}
}

func TestFixes(t *testing.T) {
	n := build(t, "fix a 100 200 300\nfix a 100 200 300\na b 1 0 0\n")
	i, _ := n.Lookup("a")
	if s := n.Stations[i]; !s.Fixed || s.Fix != (geom.Vec3{E: 100, N: 200, Z: 300}) {
		t.Errorf("fixed station %+v", s)
	}
	j, _ := n.Lookup("b")
	if n.Stations[j].Fixed {
		t.Error("b is fixed")
	}
	n = build(t, "fix lonely 1 2 3\n")
	if len(n.Stations) != 1 || !n.Stations[0].Fixed {
		t.Errorf("a fix alone gives %+v", n.Stations)
	}
}

func TestConflictingFixes(t *testing.T) {
	root, err := svy.Parse("t.svy", "fix a 1 2 3\nfix b 1 2 4\nequate a b\na c 1 0 0\n")
	if err != nil {
		t.Fatal(err)
	}
	_, err = network.Build(root)
	var e *svy.Error
	if !errors.As(err, &e) || e.Pos.Line != 2 || !strings.Contains(e.Msg, "already fixed elsewhere at 1:1") {
		t.Errorf("got %v", err)
	}
}

func TestBuildReportsALegThatCannotReduce(t *testing.T) {
	root, err := svy.Parse("t.svy", "a b 10 0 5\n")
	if err != nil {
		t.Fatal(err)
	}
	root.Legs[0].Fore.HasCompass = false
	_, err = network.Build(root)
	var e *svy.Error
	if !errors.As(err, &e) || e.Pos.Line != 1 || !strings.Contains(e.Msg, "no compass") {
		t.Errorf("got %v", err)
	}
}

func TestComponents(t *testing.T) {
	n := build(t, "a b 1 0 0\nc d 1 0 0\nb e 1 0 0\nfix z 0 0 0\nd f 1 0 0\n")
	comps := n.Components()
	if len(comps) != 3 {
		t.Fatalf("components %v", comps)
	}
	name := func(c []int) string {
		var s []string
		for _, i := range c {
			s = append(s, n.Stations[i].Name)
		}
		return strings.Join(s, " ")
	}
	got := []string{name(comps[0]), name(comps[1]), name(comps[2])}
	if strings.Join(got, "|") != "a b e|c d f|z" {
		t.Errorf("components %q", got)
	}
}

func TestAdjacent(t *testing.T) {
	n := build(t, "a b 1 0 0\nb c 1 0 0\nb d 1 0 0\nequate c d\n")
	adj := n.Adjacent()
	b, _ := n.Lookup("b")
	c, _ := n.Lookup("c")
	if len(adj[b]) != 3 || len(adj[c]) != 2 {
		t.Errorf("adjacency %v", adj)
	}
	self := build(t, "a b 1 0 0\nequate a b\n")
	if adj := self.Adjacent(); len(adj[0]) != 1 {
		t.Errorf("a leg to itself is listed %d times", len(adj[0]))
	}
}
