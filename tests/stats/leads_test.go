package stats_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

func leads(t *testing.T, src string) ([]stats.Lead, []svy.Mark, *network.Network) {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := adjust.Adjust(n)
	if err != nil {
		t.Fatal(err)
	}
	l, lost := stats.Leads(root, n, r.At)
	return l, lost, n
}

const marked = `
fix top 0 0 300
top a 20 - DOWN
a b 30 90 0
b c 15 - DOWN
c d 10 0 0
mark entrance top "main entrance"
mark lead a "crawl going north"
mark aven b
mark sump d "sump 1"
mark dig c
mark closed c
mark lead nowhere
mark lead a "the same crawl again"
`

func TestLeadsDeepestFirst(t *testing.T) {
	got, lost, n := leads(t, marked)
	if len(got) != 3 {
		t.Fatalf("leads %+v", got)
	}
	var names []string
	for _, l := range got {
		names = append(names, l.Mark.Kind+" "+n.Stations[l.Station].Name)
	}
	if strings.Join(names, ", ") != "sump d, lead a, aven b" {
		t.Errorf("order %v", names)
	}
	if !got[0].HasDepth || math.Abs(got[0].Depth-35) > 1e-9 || got[0].Mark.Note != "sump 1" {
		t.Errorf("sump %+v", got[0])
	}
	if got[1].Mark.Note != "the same crawl again" {
		t.Errorf("a station marked twice keeps the later note: %+v", got[1])
	}
	if len(lost) != 1 || lost[0].Station != "nowhere" {
		t.Errorf("lost %+v", lost)
	}
}

func TestLeadsWithoutAnEntrance(t *testing.T) {
	got, _, n := leads(t, "a b 10 0 0\nb c 5 - DOWN\nmark lead c\nmark dig b\n")
	if len(got) != 2 || got[0].HasDepth || n.Stations[got[0].Station].Name != "c" {
		t.Errorf("leads %+v", got)
	}
}

func TestMarkProblems(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"mark lead\n", "takes a kind, a station"},
		{"mark tunnel a\n", "unknown mark \"tunnel\": use one of entrance, lead"},
		{"mark lead a! \"x\"\n", "not a station name"},
		{"mark lead a crawl\n", "put the note in quotes"},
	} {
		if _, err := svy.Parse("t.svy", c.src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q gave %v", c.src, err)
		}
	}
}
