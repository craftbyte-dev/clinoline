package stats_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

func reduced(t *testing.T, src string) (*network.Network, []geom.Vec3) {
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
	return n, r.At
}

func TestCompare(t *testing.T) {
	old, oldAt := reduced(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc d 5 90 0\nb - 1 0 0\nb gone 2 0 0\n")
	cur, curAt := reduced(t, "fix a 0 0 0\na b 10 0 0\nb c 10 92 0\nc d 5 90 0\nb - 1 0 0\nd new 3 0 0\n")
	c := stats.Compare(old, oldAt, cur, curAt, 0.01)
	if len(c.Moved) != 2 || c.Same != 2 {
		t.Fatalf("moved %+v same %d", c.Moved, c.Same)
	}
	// d hangs off c, so it moves exactly as c does; turning b c by two
	// degrees swings c through a chord of 2 * 10 * sin 1
	chord := 2 * 10 * math.Sin(math.Pi/180)
	for _, m := range c.Moved {
		if math.Abs(m.By().Len()-chord) > 1e-6 {
			t.Errorf("%s moved %v, want %v", m.Name, m.By().Len(), chord)
		}
	}
	if c.Moved[0].Name != "c" || c.Moved[1].Name != "d" {
		t.Errorf("a tie is not kept in file order: %s %s", c.Moved[0].Name, c.Moved[1].Name)
	}
	if strings.Join(c.Added, " ") != "new" || strings.Join(c.Removed, " ") != "gone" {
		t.Errorf("added %v removed %v", c.Added, c.Removed)
	}
}

func TestCompareThreshold(t *testing.T) {
	old, oldAt := reduced(t, "fix a 0 0 0\na b 10 0 0\n")
	cur, curAt := reduced(t, "fix a 0 0 0\na b 10.005 0 0\n")
	if c := stats.Compare(old, oldAt, cur, curAt, 0.01); len(c.Moved) != 0 || c.Same != 2 {
		t.Errorf("a 5 mm change counted: %+v", c)
	}
	if c := stats.Compare(old, oldAt, cur, curAt, 0.001); len(c.Moved) != 1 {
		t.Errorf("a 5 mm change missed: %+v", c)
	}
}
