package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const courseFile = `
fix a 0 0 0
fix b 10 0 0
fix c 10 10 0
fix d 0 10 0
a b 10.1 92 0.5
b c 10.1 2 0.5
c d 10.1 272 0.5
d a 10.1 182 0.5
`

func TestCalib(t *testing.T) {
	r := run(t, courseFile, "calib", "-")
	if r.code != cli.OK {
		t.Fatalf("code %d: %s", r.code, r.stderr)
	}
	for _, w := range []string{"compass        4  +2.00 deg", "clino          4  +0.50 deg", "calibrate compass zero 2.00", "calibrate clino zero 0.50", "calibrate tape zero 0.100"} {
		if !strings.Contains(r.stdout, w) {
			t.Errorf("no %q in\n%s", w, r.stdout)
		}
	}
	r = run(t, courseFile, "calib", "-legs", "-")
	if !strings.Contains(r.stdout, "a b  10.100  10.000    +2.00  +0.50") {
		t.Errorf("legs\n%s", r.stdout)
	}
}

func TestCalibProblems(t *testing.T) {
	r := run(t, "fix a 0 0 0\nfix b 1 0 0\na b 1 90 0\n", "calib", "-")
	if r.code != cli.Problems || !strings.Contains(r.stderr, "at least three legs") {
		t.Errorf("one leg gave %+v", r)
	}
	r = run(t, "fix a 0 0 0\nfix b 10 0 0\nfix c 10 10 0\na b 10 90 0\nb c 10 0 0\nc a 14.1421 225 0\n", "calib", "-")
	if !strings.Contains(r.stdout, "read true") {
		t.Errorf("true instruments\n%s", r.stdout)
	}
	r = run(t, "a b x 0 0\n", "calib", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
}
