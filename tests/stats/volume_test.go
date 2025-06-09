package stats_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

func volume(t *testing.T, src string) (stats.Volume, *network.Network) {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	w, _ := passage.Collect(root, n)
	return stats.Estimate(n, w), n
}

func TestVolumeOfATube(t *testing.T) {
	// a round tube 2 m across and 10 m long
	v, _ := volume(t, "a b 10 0 0\nwalls a 1 1 1 1\nwalls b 1 1 1 1\n")
	if math.Abs(v.Total-10*math.Pi) > 1e-9 || v.Legs != 1 || v.Length != 10 || v.Biggest != 0 {
		t.Errorf("volume %+v", v)
	}
}

func TestVolumeAveragesTheEnds(t *testing.T) {
	v, n := volume(t, `
a b 10 0 0
b c 4 0 0
c d 5 0 0
b - 2 90 0
flags duplicate
b c 4 0 0
walls a 1 1 1 1
walls b 2 2 1 1
walls c 2 2 - 1
walls d 2 2 1 1
`)
	// only a to b has a full section at both ends
	want := (math.Pi + 2*math.Pi) / 2 * 10
	if math.Abs(v.Total-want) > 1e-9 || v.Legs != 1 {
		t.Errorf("volume %+v, want %v", v, want)
	}
	if b := n.Legs[v.Biggest]; n.Stations[b.From].Name != "a" {
		t.Errorf("biggest %+v", b)
	}
}

func TestNoWallsNoVolume(t *testing.T) {
	if v, _ := volume(t, "a b 10 0 0\n"); v.Total != 0 || v.Legs != 0 || v.Biggest != -1 {
		t.Errorf("volume %+v", v)
	}
}
