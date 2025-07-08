package cli_test

import (
	"encoding/json"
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

func TestCheckJSON(t *testing.T) {
	r := run(t, "fix a 0 0 0\na b 10 0 0\nb c 60 90 0\n", "check", "-json", "-")
	var got []struct {
		File    string
		Line    int
		Col     int
		Message string
	}
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("%v\n%s", err, r.stdout)
	}
	if r.code != cli.Problems || len(got) != 1 || got[0].File != "stdin" || got[0].Line != 3 || got[0].Col != 1 || !strings.Contains(got[0].Message, "60.0 m") {
		t.Errorf("check -json gave %d %+v", r.code, got)
	}
	r = run(t, "fix a 0 0 0\na b 10 0 0\n", "check", "-json", "-")
	if r.code != cli.OK || r.stdout != "[]\n" {
		t.Errorf("clean check -json gave %+v", r)
	}
}

func TestCheckNear(t *testing.T) {
	src := "fix a 0 0 0\na b 10 0 0\na c 10.03 0 0\n"
	if r := run(t, src, "check", "-"); r.code != cli.Problems || !strings.Contains(r.stdout, "b and c are 0.030 m apart") {
		t.Errorf("default gave %+v", r)
	}
	if r := run(t, src, "check", "-near", "0.02", "-"); r.code != cli.OK {
		t.Errorf("-near 0.02 gave %+v", r)
	}
}
