package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

func TestCheck(t *testing.T) {
	r := run(t, "fix a 0 0 0\na b 10 0 0\nb c 60 90 0\n", "check", "-")
	if r.code != cli.Problems || !strings.Contains(r.stdout, "stdin:3:1: b to c is 60.0 m") || !strings.Contains(r.stderr, "1 thing to look at") {
		t.Errorf("check gave %+v", r)
	}
	r = run(t, "fix a 0 0 0\na b 10 0 0\nb c 60 90 0\n", "check", "-long", "100", "-")
	if r.code != cli.OK || r.stdout != "nothing to query\n" {
		t.Errorf("check -long 100 gave %+v", r)
	}
	r = run(t, "a b x 0 0\n", "check", "-")
	if r.code != cli.Problems || !strings.Contains(r.stderr, "length") {
		t.Errorf("bad file gave %+v", r)
	}
	r = run(t, "fix a 0 0 0\na b 60 0 0\nb c 60 90 0\n", "check", "-")
	if !strings.Contains(r.stderr, "2 things to look at") {
		t.Errorf("two issues gave %q", r.stderr)
	}
}
