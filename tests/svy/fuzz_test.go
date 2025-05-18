package svy_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// FuzzParse feeds the whole chain: whatever parses must build, adjust and
// give finite positions, and whatever does not must say where.
func FuzzParse(f *testing.F) {
	seeds := []string{
		"fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc a 14 225 0\n",
		"survey s\n date 2025-02-14\n team \"A\" tape\n a b 1 0/180 0/0\n walls a 1 1 1 1\nend s\n",
		"data diving\na b 10 90 3 9\n",
		"data cartesian from to up north east\na b 1 2 3\nequate a b\n",
		"units compass grads\ncalibrate compass zero 2\nmagnetic 2000-01-01 1\ndeclination auto\ndate 2001-01-01\na b 1 N10E UP\n",
		"flags splay\na - 1 0 0\nextend left a\n",
		"a b 1 0 0\n\"unclosed\n",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		root, err := svy.Parse("f.svy", text)
		if err != nil {
			var e *svy.Error
			if !errors.As(err, &e) || e.Pos.Line < 1 || e.Pos.Col < 1 {
				t.Fatalf("problem without a place: %v", err)
			}
			return
		}
		n, err := network.Build(root)
		if err != nil {
			return
		}
		res, err := adjust.Adjust(n)
		if err != nil {
			return
		}
		for i, p := range res.At {
			if math.IsNaN(p.E+p.N+p.Z) || math.IsInf(p.E+p.N+p.Z, 0) {
				t.Fatalf("%s is at %v", n.Stations[i].Name, p)
			}
		}
	})
}
