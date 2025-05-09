package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

func TestReduceJSON(t *testing.T) {
	r := run(t, "fix a 0 0 0\na b 10 90 0\nb - 1 0 0\nequate b c\n", "reduce", "-json", "-")
	var got []struct {
		Name    string
		At      struct{ East, North, Up float64 }
		Fixed   bool
		Aliases []string
	}
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil || r.code != cli.OK {
		t.Fatalf("%v\n%s", err, r.stdout)
	}
	if len(got) != 2 || !got[0].Fixed || got[1].At.East != 10 || got[1].At.North != 0 || len(got[1].Aliases) != 1 {
		t.Errorf("stations %+v", got)
	}
	r = run(t, "fix a 0 0 0\na b 10 90 0\nb - 1 0 0\n", "reduce", "-json", "-splays", "-")
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil || len(got) != 3 {
		t.Errorf("with splays %v %+v", err, got)
	}
	r = run(t, "", "reduce", "-json", "-")
	if r.stdout != "[]\n" {
		t.Errorf("no stations gave %q", r.stdout)
	}
}

func TestLoopsJSON(t *testing.T) {
	r := run(t, twoLoops, "loops", "-json", "-")
	var got []struct {
		Legs     int
		Length   float64
		Misses   float64
		Percent  float64
		Stations []string
	}
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("%v\n%s", err, r.stdout)
	}
	if len(got) != 2 || got[0].Percent != 1.23 || got[0].Misses != 0.5 || got[0].Length != 40.5 || len(got[0].Stations) != 4 {
		t.Errorf("loops %+v", got)
	}
	r = run(t, "a b 1 0 0\n", "loops", "-json", "-")
	if r.stdout != "[]\n" {
		t.Errorf("a tree gave %q", r.stdout)
	}
}

func TestStatsJSON(t *testing.T) {
	r := run(t, shaft, "stats", "-json", "-")
	var got map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("%v\n%s", err, r.stdout)
	}
	if got["length"] != 125.0 || got["depth"] != 55.0 || got["highest"] != "top" || got["splays"] != 1.0 {
		t.Errorf("stats %v", got)
	}
	r = run(t, "", "stats", "-json", "-")
	var empty map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &empty); err != nil || empty["highest"] != nil || empty["stations"] != 0.0 {
		t.Errorf("empty stats %v %v", err, empty)
	}
}
