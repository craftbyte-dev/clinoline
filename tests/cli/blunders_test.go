package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

func theta(bad string) string {
	return "fix a 0 0 0\na p 10 0 0\np b 11.1803399 90 26.5650512\na q 10 90 0\n" + bad +
		"\na r 7.0710678 45 0\nr b 8.6602540 45 35.2643897\n"
}

func TestBlundersNamesTheLine(t *testing.T) {
	r := run(t, theta("q b 11.1803399 180 26.5650512"), "blunders", "-")
	if r.code != cli.OK {
		t.Fatalf("code %d: %s", r.code, r.stderr)
	}
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if !strings.HasPrefix(lines[0], "score") {
		t.Errorf("header %q", lines[0])
	}
	if !strings.Contains(lines[1], "a to b, 2 legs") || !strings.Contains(lines[1], "stdin:5:1 q to b, compass read from the wrong end") {
		t.Errorf("worst line %q", lines[1])
	}
	if !strings.Contains(lines[1], "20.00 m") {
		t.Errorf("gap missing from %q", lines[1])
	}
}

func TestBlundersTapeAndCompass(t *testing.T) {
	r := run(t, theta("q b 20.1803399 0 26.5650512"), "blunders", "-")
	if !strings.Contains(r.stdout, "tape out by -9.00 m") {
		t.Errorf("tape\n%s", r.stdout)
	}
	r = run(t, theta("q b 11.1803399 30 26.5650512"), "blunders", "-")
	if !strings.Contains(r.stdout, "compass out by -30.0 degrees") {
		t.Errorf("compass\n%s", r.stdout)
	}
}

func TestBlundersQuietWhenTheLoopsAgree(t *testing.T) {
	r := run(t, theta("q b 11.1803399 0 26.5650512"), "blunders", "-")
	if r.code != cli.OK || !strings.Contains(r.stdout, "no traverse scores over 3") {
		t.Errorf("clean\n%s", r.stdout)
	}
	r = run(t, theta("q b 11.1803399 0 26.5650512"), "blunders", "-all", "-")
	if got := strings.Count(r.stdout, "no single reading explains it"); got != 3 {
		t.Errorf("-all listed %d traverses\n%s", got, r.stdout)
	}
	r = run(t, "a b 1 0 0\n", "blunders", "-")
	if !strings.Contains(r.stdout, "no loops") {
		t.Errorf("tree\n%s", r.stdout)
	}
}

func TestBlundersPartialExplanation(t *testing.T) {
	// a reversed compass that was also misread by a little
	r := run(t, theta("q b 11.1803399 184 26.5650512"), "blunders", "-")
	if !strings.Contains(r.stdout, "compass read from the wrong end, still 0.70 m out") {
		t.Errorf("partial\n%s", r.stdout)
	}
}

func TestBlundersOneLegTraverseAndBadFlags(t *testing.T) {
	r := run(t, "fix a 0 0 0\na b 10 0 0\na b 10 180 0\na b 10.02 0 0\n", "blunders", "-")
	if !strings.Contains(r.stdout, "a to b ") || strings.Contains(r.stdout, "legs") {
		t.Errorf("single legs\n%s", r.stdout)
	}
	r = run(t, "a b 1 0 0\n", "blunders", "-over", "-2", "-")
	if r.code != cli.Usage {
		t.Errorf("negative threshold gave %d", r.code)
	}
	r = run(t, "a b x 0 0\n", "blunders", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
}
