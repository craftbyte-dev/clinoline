package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

func twoFiles(t *testing.T, a, b string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	pa, pb := filepath.Join(dir, "old.svy"), filepath.Join(dir, "new.svy")
	if err := os.WriteFile(pa, []byte(a), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pb, []byte(b), 0o644); err != nil {
		t.Fatal(err)
	}
	return pa, pb
}

func TestDiff(t *testing.T) {
	a, b := twoFiles(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nb gone 1 0 0\n", "fix a 0 0 0\na b 10 0 0\nb c 10.5 90 0\nc new 1 0 0\n")
	r := run(t, "", "diff", a, b)
	want := "" +
		"station  moved    east   north      up\n" +
		"c        0.500  +0.500  +0.000  +0.000\n" +
		"\n" +
		"new: new\n" +
		"gone: gone\n" +
		"1 station moved more than 0.01 m, 2 within it\n"
	if r.code != cli.OK || r.stdout != want {
		t.Errorf("diff gave %d\n%s\nwant\n%s", r.code, r.stdout, want)
	}
	r = run(t, "", "diff", "-q", a, b)
	if r.code != cli.Problems || r.stdout != "" {
		t.Errorf("-q gave %+v", r)
	}
	r = run(t, "", "diff", "-q", a, a)
	if r.code != cli.OK {
		t.Errorf("-q on the same file gave %+v", r)
	}
	r = run(t, "", "diff", a, a)
	if r.stdout != "0 stations moved more than 0.01 m, 4 within it\n" {
		t.Errorf("same file\n%s", r.stdout)
	}
}

func TestDiffProblems(t *testing.T) {
	a, bad := twoFiles(t, "a b 1 0 0\n", "a b x 0 0\n")
	for _, args := range [][]string{{"diff", a}, {"diff", "-over", "-1", a, a}} {
		if r := run(t, "", args...); r.code != cli.Usage {
			t.Errorf("%v gave %+v", args, r)
		}
	}
	if r := run(t, "", "diff", a, bad); r.code != cli.Problems {
		t.Errorf("bad new file gave %+v", r)
	}
	if r := run(t, "", "diff", bad, a); r.code != cli.Problems {
		t.Errorf("bad old file gave %+v", r)
	}
}
