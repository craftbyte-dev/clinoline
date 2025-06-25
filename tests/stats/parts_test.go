package stats_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

func TestParts(t *testing.T) {
	root, err := svy.Parse("t.svy", `
fix a 0 0 100
a b 10 0 0
survey shaft
  /b 1 20 - DOWN
  1 - 3 0 0
  1 2 5 90 0
end
survey empty
end
survey low
  /shaft.2 x 8 0 -10
  flags duplicate
  /shaft.2 x 8 0 -10
end
`)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := network.Build(root)
	r, _ := adjust.Adjust(n)
	parts := stats.Parts(root, n, r.At)
	if len(parts) != 3 {
		t.Fatalf("parts %+v", parts)
	}
	want := []stats.Part{
		{Name: "(top level)", Length: 10, Legs: 1, Top: 100, Bottom: 100},
		{Name: "shaft", Length: 25, Legs: 2, Top: 100, Bottom: 80},
		{Name: "low", Length: 8, Legs: 1, Top: 80, Bottom: 80 - 8*math.Sin(10*math.Pi/180)},
	}
	for i, w := range want {
		p := parts[i]
		if p.Name != w.Name || p.Legs != w.Legs || math.Abs(p.Length-w.Length) > 1e-9 || math.Abs(p.Top-w.Top) > 1e-6 || math.Abs(p.Bottom-w.Bottom) > 1e-6 {
			t.Errorf("part %d is %+v, want %+v", i, p, w)
		}
	}
}
