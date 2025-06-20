package extend_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/extend"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

func lay(t *testing.T, src string) (*network.Network, extend.Elevation) {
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
	dirs, problems := extend.Collect(root, n)
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	return n, extend.Lay(n, r.At, dirs)
}

func x(t *testing.T, n *network.Network, e extend.Elevation, name string) float64 {
	t.Helper()
	i, ok := n.Lookup(name)
	if !ok {
		t.Fatalf("no %s", name)
	}
	return e.X[i]
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestUnrollsAWindingPassage(t *testing.T) {
	// the passage turns every leg, but the elevation reads straight on
	n, e := lay(t, "fix a 0 0 100\na b 10 0 -30\nb c 10 90 0\nc d 10 200 10\n")
	h := 10 * math.Cos(math.Pi/6)
	want := map[string]float64{"a": 0, "b": h, "c": h + 10, "d": h + 10 + 10*math.Cos(10*math.Pi/180)}
	for name, w := range want {
		if got := x(t, n, e, name); !near(got, w) {
			t.Errorf("%s at %v, want %v", name, got, w)
		}
	}
	d, _ := n.Lookup("d")
	if !near(e.Z[d], 100-5+10*math.Sin(10*math.Pi/180)) {
		t.Errorf("d height %v", e.Z[d])
	}
}

func TestExtendDirections(t *testing.T) {
	n, e := lay(t, `
fix a 0 0 0
a b 10 0 0
b c 10 0 0
c d 10 0 0
d f 10 0 0
b side 5 90 0
extend left b
extend reverse d
`)
	// from b everything runs left, then turns back right at d
	want := map[string]float64{"a": 0, "b": 10, "c": 0, "d": -10, "f": 0, "side": 5}
	for name, w := range want {
		if got := x(t, n, e, name); !near(got, w) {
			t.Errorf("%s at %v, want %v", name, got, w)
		}
	}
}

func TestExtendRightAndAtTheStart(t *testing.T) {
	n, e := lay(t, "fix a 0 0 0\na b 10 0 0\nb c 10 0 0\nextend left a\nextend right b\n")
	if got := x(t, n, e, "b"); !near(got, -10) {
		t.Errorf("b at %v", got)
	}
	if got := x(t, n, e, "c"); !near(got, 0) {
		t.Errorf("c at %v", got)
	}
}

func TestSplaysAreProjectedOntoThePassage(t *testing.T) {
	n, e := lay(t, "fix a 0 0 0\na b 10 90 0\nb - 3 90 0\nb - 2 0 20\nb w 4 270 0\nflags splay\nw v 1 90 0\n")
	if got := x(t, n, e, "~1"); !near(got, 13) {
		t.Errorf("splay along the passage at %v", got)
	}
	// a splay square to the passage does not move along the sheet
	if got := x(t, n, e, "~2"); !near(got, 10) {
		t.Errorf("splay across the passage at %v", got)
	}
	// w is reached walking west from b, so it is 4 on from b, and the
	// splay to v points back east, a metre back along the passage
	if got := x(t, n, e, "w"); !near(got, 14) {
		t.Errorf("w at %v", got)
	}
	if got := x(t, n, e, "v"); !near(got, 13) {
		t.Errorf("a station only a splay reaches is at %v", got)
	}
}

func TestShaftsKeepTheirPlace(t *testing.T) {
	n, e := lay(t, "fix a 0 0 50\na b 20 - DOWN\nb c 5 90 0\nb - 1 0 0\n")
	if got := x(t, n, e, "b"); !near(got, 0) {
		t.Errorf("the foot of the shaft at %v", got)
	}
	if got := x(t, n, e, "c"); !near(got, 5) {
		t.Errorf("c at %v", got)
	}
	b, _ := n.Lookup("b")
	if !near(e.Z[b], 30) {
		t.Errorf("b height %v", e.Z[b])
	}
}

func TestLoopsAndSeparatePieces(t *testing.T) {
	n, e := lay(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc a 14.1421356 225 0\np q 3 0 0\n")
	if got := x(t, n, e, "q"); !near(got, 3) {
		t.Errorf("second piece at %v", got)
	}
	for i, d := range e.Dir {
		if d != 1 && d != -1 {
			t.Errorf("%s has direction %d", n.Stations[i].Name, d)
		}
	}
}

func TestExtendProblems(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"extend left\n", "takes left, right or reverse"},
		{"extend up a\n", "expected left, right or reverse"},
		{"extend left a!\n", "not a station name"},
		{"extend left a\nextend right a\n", "already has an extend at 1:1"},
	} {
		if _, err := svy.Parse("t.svy", c.src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q gave %v", c.src, err)
		}
	}
	root, _ := svy.Parse("t.svy", "a b 1 0 0\nextend left zz\n")
	n, _ := network.Build(root)
	_, problems := extend.Collect(root, n)
	if len(problems) != 1 || !strings.Contains(problems[0].Error(), "t.svy:2:1: extend for zz") {
		t.Errorf("problems %v", problems)
	}
	if svy.Reverse.String() != "reverse" {
		t.Error("direction names")
	}
}

func TestProjectedElevation(t *testing.T) {
	root, _ := svy.Parse("t.svy", "fix a 0 0 0\na b 10 90 0\nb c 10 0 -20\n")
	n, _ := network.Build(root)
	r, _ := adjust.Adjust(n)
	b, _ := n.Lookup("b")
	c, _ := n.Lookup("c")
	// looking north, east runs to the right
	north := extend.Project(r.At, 0)
	if !near(north.X[b], 10) || !near(north.X[c], 10) {
		t.Errorf("looking north b at %v, c at %v", north.X[b], north.X[c])
	}
	// looking east, south runs to the right, so c, north of b, is left
	east := extend.Project(r.At, 90)
	if !near(east.X[b], 0) || !(east.X[c] < -9) || !near(east.Z[c], r.At[c].Z) {
		t.Errorf("looking east b at %v, c at %v", east.X[b], east.X[c])
	}
	for _, d := range east.Dir {
		if d != 1 {
			t.Errorf("direction %d", d)
		}
	}
	// and looking west the sheet is the mirror of looking east
	if west := extend.Project(r.At, 270); !near(west.X[c], -east.X[c]) || !near(west.X[b], 0) {
		t.Errorf("looking west c at %v", west.X[c])
	}
}
