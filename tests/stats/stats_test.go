package stats_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

func summarise(t *testing.T, src string) (*network.Network, stats.Summary) {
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
	return n, stats.Summarise(n, r.At)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestLengthsByKind(t *testing.T) {
	_, s := summarise(t, `
fix a 0 0 100
a b 10 0 -30
b c 20 90 0
b - 1.5 0 0
b - 2.5 180 0
flags duplicate
b c 20 90 0
flags surface
a z 50 270 0
`)
	if !near(s.Length, 30) || !near(s.Horizontal, 10*math.Cos(math.Pi/6)+20) {
		t.Errorf("length %v horizontal %v", s.Length, s.Horizontal)
	}
	if !near(s.Splay, 4) || s.Splays != 2 || !near(s.Duplicate, 20) || !near(s.Surface, 50) {
		t.Errorf("left out %+v", s)
	}
	if s.Legs != 2 || s.Stations != 4 || s.Fixes != 1 || s.Loops != 1 {
		t.Errorf("counts %+v", s)
	}
	if s.Longest != 1 {
		t.Errorf("longest leg %d", s.Longest)
	}
}

func TestDepthAndExtent(t *testing.T) {
	n, s := summarise(t, `
fix top 0 0 300
top a 30 - DOWN
a b 40 90 0
b c 25 - DOWN
c d 30 0 0
a - 50 270 0
`)
	if !near(s.Depth, 55) {
		t.Errorf("depth %v", s.Depth)
	}
	// c and d are level, so either may come out lowest
	low := n.Stations[s.Lowest].Name
	if n.Stations[s.Highest].Name != "top" || (low != "c" && low != "d") {
		t.Errorf("highest %s lowest %s", n.Stations[s.Highest].Name, low)
	}
	// the splay end 50 m west is not a station, so the widest pair is the
	// entrance shaft and d
	if !near(s.Extent, 50) {
		t.Errorf("extent %v", s.Extent)
	}
	pair := n.Stations[s.ExtentFrom].Name + " " + n.Stations[s.ExtentTo].Name
	if pair != "top d" && pair != "d top" && pair != "a d" && pair != "d a" {
		t.Errorf("extent between %s", pair)
	}
	if !s.Min.Near(geom.Vec3{Z: 245}, 1e-9) || !s.Max.Near(geom.Vec3{E: 40, N: 30, Z: 300}, 1e-9) {
		t.Errorf("box %v to %v", s.Min, s.Max)
	}
}

func TestHighestNeedNotComeFirst(t *testing.T) {
	n, s := summarise(t, "fix low 0 0 0\nlow up 20 - UP\nup over 5 0 10\n")
	if n.Stations[s.Highest].Name != "over" || n.Stations[s.Lowest].Name != "low" {
		t.Errorf("highest %s lowest %s", n.Stations[s.Highest].Name, n.Stations[s.Lowest].Name)
	}
}

func TestEmptyAndLonely(t *testing.T) {
	_, s := summarise(t, "")
	if s.Stations != 0 || s.Highest != -1 || s.Longest != -1 || s.Extent != 0 {
		t.Errorf("empty %+v", s)
	}
	_, s = summarise(t, "fix a 5 5 5\n")
	if s.Stations != 1 || s.Depth != 0 || s.Extent != 0 || s.Highest != 0 {
		t.Errorf("one station %+v", s)
	}
}

func TestHull(t *testing.T) {
	at := []geom.Vec3{{E: 0, N: 0}, {E: 4, N: 0}, {E: 4, N: 4}, {E: 0, N: 4}, {E: 2, N: 2}, {E: 2, N: 0}, {E: 4, N: 4, Z: 9}}
	idx := []int{0, 1, 2, 3, 4, 5, 6}
	hull := stats.Hull(idx, at)
	if len(hull) != 4 || hull[0] != 0 || hull[1] != 1 {
		t.Errorf("hull %v", hull)
	}
	if got := stats.Hull([]int{0, 4}, at); len(got) != 2 {
		t.Errorf("two points %v", got)
	}
}

func TestExtentMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for trial := range 20 {
		at := make([]geom.Vec3, 60)
		idx := make([]int, len(at))
		for i := range at {
			at[i] = geom.Vec3{E: rng.Float64()*100 - 50, N: rng.Float64()*30 + float64(trial), Z: rng.Float64()}
			idx[i] = i
		}
		best := 0.0
		for i := range at {
			for j := range at {
				best = math.Max(best, at[i].Sub(at[j]).HLen())
			}
		}
		hull := stats.Hull(idx, at)
		got := 0.0
		for _, i := range hull {
			for _, j := range hull {
				got = math.Max(got, at[i].Sub(at[j]).HLen())
			}
		}
		if !near(got, best) {
			t.Errorf("trial %d: hull gives %v, brute force %v", trial, got, best)
		}
	}
}
