package adjust_test

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
)

// randomCave builds a tree of n stations with extra legs closing loops,
// every reading drawn from a fixed seed.
func randomCave(n, loops int, seed int64) string {
	rng := rand.New(rand.NewSource(seed))
	var b strings.Builder
	b.WriteString("fix s0 0 0 0\n")
	leg := func(a, c int) {
		fmt.Fprintf(&b, "s%d s%d %.2f %.1f %.1f\n", a, c, 2+rng.Float64()*13, rng.Float64()*359, rng.Float64()*60-30)
	}
	for i := 1; i < n; i++ {
		leg(rng.Intn(i), i)
	}
	for range loops {
		a, c := rng.Intn(n), rng.Intn(n)
		if a != c {
			leg(a, c)
		}
	}
	return b.String()
}

func TestParallelRoutesAverage(t *testing.T) {
	n, r := solve(t, "fix a 0 0 0\na b 10 30 5\na b 10 30 5\na b 10 30 5\n")
	b, _ := n.Lookup("b")
	got := r.Cov(b, b)
	want := n.Legs[0].Cov.Scale(1.0 / 3)
	for i := range 3 {
		for j := range 3 {
			if math.Abs(got[i][j]-want[i][j]) > 1e-12 {
				t.Fatalf("three equal routes give %v, want %v", got, want)
			}
		}
	}
}

func TestCovarianceAgainstTheSchurComplement(t *testing.T) {
	// a chain a - b - c with b and c unknown: c's variance is the sum of
	// its two legs, b's is its own leg's, and their cross block is b's
	n, r := solve(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nb d 1 0 0\nc e 1 0 0\nc f 1 0 0\n")
	b, _ := n.Lookup("b")
	c, _ := n.Lookup("c")
	ab, bc := n.Legs[0].Cov, n.Legs[1].Cov
	check := func(name string, got, want geom.Mat3) {
		for i := range 3 {
			for j := range 3 {
				if math.Abs(got[i][j]-want[i][j]) > 1e-12 {
					t.Errorf("%s is %v, want %v", name, got, want)
					return
				}
			}
		}
	}
	check("cov b", r.Cov(b, b), ab)
	check("cov c", r.Cov(c, c), ab.Add(bc))
	check("cov b c", r.Cov(b, c), ab)
	check("cov c b", r.Cov(c, b), ab)
}

func TestLargeNetworkIsConsistent(t *testing.T) {
	n, r := solve(t, randomCave(3000, 600, 11))
	for li, l := range n.Legs {
		want := r.At[l.To].Sub(r.At[l.From])
		if got := l.Vector.Add(r.Correction[li]); !got.Near(want, 1e-6) {
			t.Fatalf("leg %d adjusted to %v but stations differ by %v", li, got, want)
		}
	}
	s0, _ := n.Lookup("s0")
	if r.At[s0] != (geom.Vec3{}) {
		t.Errorf("the fix moved to %v", r.At[s0])
	}
}

func BenchmarkAdjust(b *testing.B) {
	n := build(&testing.T{}, randomCave(2000, 500, 3))
	b.ResetTimer()
	for range b.N {
		if _, err := adjust.Adjust(n); err != nil {
			b.Fatal(err)
		}
	}
}
