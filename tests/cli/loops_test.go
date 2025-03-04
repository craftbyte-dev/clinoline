package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const twoLoops = `
fix a 0 0 0
a b 10 0 0
b c 10 90 0
c d 10.5 180 0
d a 10 270 0
b e 10 0 0
e f 10 90 0
f c 10.05 180 0
`

func TestLoopsWorstFirst(t *testing.T) {
	r := run(t, twoLoops, "loops", "-")
	if r.code != cli.OK {
		t.Fatalf("code %d: %s", r.code, r.stderr)
	}
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if len(lines) != 5 {
		t.Fatalf("output\n%s", r.stdout)
	}
	if !strings.HasPrefix(lines[0], "loop  legs  length  misses") {
		t.Errorf("header %q", lines[0])
	}
	if !strings.Contains(lines[1], "0.500") || !strings.Contains(lines[1], "1.23%") {
		t.Errorf("worst loop first: %q", lines[1])
	}
	if !strings.Contains(lines[2], "0.050") || !strings.Contains(lines[2], "0.12%") {
		t.Errorf("second loop %q", lines[2])
	}
	if lines[4] != "2 loops, worst 1.23%, mean 0.68%" {
		t.Errorf("summary %q", lines[4])
	}
}

func TestLoopsLimit(t *testing.T) {
	r := run(t, twoLoops, "loops", "-limit", "1", "-")
	if r.code != cli.Problems || !strings.Contains(r.stderr, "1 loop misses by more than 1%") {
		t.Errorf("limit 1 gave %d %q", r.code, r.stderr)
	}
	if !strings.Contains(r.stdout, "1.23% *") || strings.Contains(r.stdout, "0.12% *") {
		t.Errorf("marks\n%s", r.stdout)
	}
	r = run(t, twoLoops, "loops", "-limit", "0.1", "-")
	if !strings.Contains(r.stderr, "2 loops miss by more than 0.1%") {
		t.Errorf("limit 0.1 gave %q", r.stderr)
	}
	r = run(t, twoLoops, "loops", "-limit", "2", "-")
	if r.code != cli.OK {
		t.Errorf("limit 2 gave %d", r.code)
	}
	r = run(t, twoLoops, "loops", "-limit", "-1", "-")
	if r.code != cli.Usage {
		t.Errorf("negative limit gave %d", r.code)
	}
}

func TestLoopsBetweenFixesAndLongLoops(t *testing.T) {
	src := "fix a 0 0 0\nfix h 70 0 0\n"
	for _, p := range [][2]string{{"a", "b"}, {"b", "c"}, {"c", "d"}, {"d", "e"}, {"e", "f"}, {"f", "g"}, {"g", "h"}} {
		src += p[0] + " " + p[1] + " 10 90 0\n"
	}
	r := run(t, src, "loops", "-")
	if !strings.Contains(r.stdout, "fixes a b c ... g h") {
		t.Errorf("short form\n%s", r.stdout)
	}
	r = run(t, src, "loops", "-stations", "-")
	if !strings.Contains(r.stdout, "fixes a b c d e f g h") {
		t.Errorf("long form\n%s", r.stdout)
	}
}

func TestLoopsInATree(t *testing.T) {
	r := run(t, "a b 10 0 0\n", "loops", "-")
	if r.code != cli.OK || !strings.Contains(r.stdout, "no loops") {
		t.Errorf("tree gave %+v", r)
	}
	r = run(t, "a b x 0 0\n", "loops", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %+v", r)
	}
}
