package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const stationFile = `
fix s.a 0 0 0
survey s
  a b 10 0 0
  b c 10 90 0
  c d 10.5 180 0
  d a 10 270 0
  b - 2 270 5
  walls b 1.2 - 2 0.5
  mark lead b "crawl"
end
equate s.b other
`

func TestStation(t *testing.T) {
	r := run(t, stationFile, "station", "-", "other")
	if r.code != cli.OK {
		t.Fatalf("code %d: %s", r.code, r.stderr)
	}
	for _, w := range []string{
		"station  s.b",
		"also     other",
		"moved    0.009 m by closing the loops",
		"walls    left 1.20 right - up 2.00 down 0.50",
		"mark     lead crawl",
		"to s.a",
		"to s.~1 (splay)",
		"stdin:4:3",
	} {
		if !strings.Contains(r.stdout, w) {
			t.Errorf("no %q in\n%s", w, r.stdout)
		}
	}
	// the leg from b back to a reads southwards
	if !strings.Contains(r.stdout, "to s.a            10.00    180.0") {
		t.Errorf("leg back to a\n%s", r.stdout)
	}
	r = run(t, stationFile, "station", "-", "s.a")
	if !strings.Contains(r.stdout, "fixed    0.000  0.000  0.000") {
		t.Errorf("fixed station\n%s", r.stdout)
	}
}

func TestStationProblems(t *testing.T) {
	r := run(t, stationFile, "station", "-", "b")
	if r.code != cli.Problems || !strings.Contains(r.stderr, "there is no station b; names are written in full, as s.a") {
		t.Errorf("short name gave %+v", r)
	}
	r = run(t, "a b 1 0 0\n", "station", "-", "zz")
	if !strings.Contains(r.stderr, "as a") {
		t.Errorf("undotted example gave %q", r.stderr)
	}
	r = run(t, "", "station", "-", "zz")
	if !strings.Contains(r.stderr, "as survey.station") {
		t.Errorf("empty file gave %q", r.stderr)
	}
	r = run(t, stationFile, "station", "-")
	if r.code != cli.Usage {
		t.Errorf("no name gave %d", r.code)
	}
	r = run(t, "a b x 0 0\n", "station", "-", "a")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
	r = run(t, "fix a 0 0 0\n", "station", "-", "a")
	if r.code != cli.OK || strings.Contains(r.stdout, "leg") {
		t.Errorf("lonely fix gave %+v", r)
	}
}
