package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, stdin string, args ...string) result {
	t.Helper()
	var out, errOut strings.Builder
	code := cli.Run(args, strings.NewReader(stdin), &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func file(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cave.svy")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHelpAndVersion(t *testing.T) {
	r := run(t, "", "help")
	if r.code != cli.OK || !strings.Contains(r.stdout, "usage: clinoline") || !strings.Contains(r.stdout, "reduce") {
		t.Errorf("help gave %+v", r)
	}
	r = run(t, "", "--version")
	if r.code != cli.OK || r.stdout != "clinoline "+cli.Version+"\n" {
		t.Errorf("version gave %+v", r)
	}
	r = run(t, "")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "usage:") {
		t.Errorf("no arguments gave %+v", r)
	}
	r = run(t, "", "survey")
	if r.code != cli.Usage || !strings.Contains(r.stderr, `unknown command "survey"`) {
		t.Errorf("unknown command gave %+v", r)
	}
}

func TestReduce(t *testing.T) {
	f := file(t, "fix a 100 200 50\na b 10 0 0\nb c 5 90 -90\nb - 1 270 0\n")
	r := run(t, "", "reduce", f)
	want := "" +
		"station     east    north  height\n" +
		"a        100.000  200.000  50.000\n" +
		"b        100.000  210.000  50.000\n" +
		"c        100.000  210.000  45.000\n"
	if r.code != cli.OK || r.stdout != want || r.stderr != "" {
		t.Errorf("reduce gave %d\n%s\nwant\n%s\nstderr %s", r.code, r.stdout, want, r.stderr)
	}
	r = run(t, "", "reduce", "-splays", f)
	if !strings.Contains(r.stdout, "~1        99.000  210.000  50.000") {
		t.Errorf("reduce -splays gave\n%s", r.stdout)
	}
}

func TestReduceFromStdinNotesFloatingPieces(t *testing.T) {
	r := run(t, "a b 10 90 0\n", "reduce", "-")
	if r.code != cli.OK || !strings.Contains(r.stdout, "b        10.000  0.000   0.000") {
		t.Errorf("stdout\n%s", r.stdout)
	}
	if !strings.Contains(r.stderr, "holding a, so it starts at the origin") {
		t.Errorf("stderr %q", r.stderr)
	}
}

func TestReduceProblems(t *testing.T) {
	r := run(t, "a b x 0 0\n", "reduce", "-")
	if r.code != cli.Problems || !strings.Contains(r.stderr, "clinoline reduce: stdin:1:5: length") {
		t.Errorf("bad survey gave %+v", r)
	}
	r = run(t, "", "reduce", filepath.Join(t.TempDir(), "missing.svy"))
	if r.code != cli.Problems || !strings.Contains(r.stderr, "missing.svy") {
		t.Errorf("missing file gave %+v", r)
	}
	r = run(t, "", "reduce")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "expected one survey file") || !strings.Contains(r.stderr, "usage: clinoline reduce") {
		t.Errorf("no file gave %+v", r)
	}
	r = run(t, "", "reduce", "-bogus", "x")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "bogus") {
		t.Errorf("bad flag gave %+v", r)
	}
	r = run(t, "", "reduce", "-h")
	if r.code != cli.OK || !strings.Contains(r.stderr, "-splays") {
		t.Errorf("-h gave %+v", r)
	}
	f := file(t, "fix a 1 2 3\nfix a 1 2 4\n")
	r = run(t, "", "reduce", f)
	if r.code != cli.Problems || !strings.Contains(r.stderr, "already fixed") {
		t.Errorf("conflicting fixes gave %+v", r)
	}
}

const square = "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc d 10.5 180 0\nd a 10 270 0\n"

func TestReduceClosesLoops(t *testing.T) {
	raw := run(t, square, "reduce", "-raw", "-")
	closed := run(t, square, "reduce", "-")
	if raw.code != cli.OK || closed.code != cli.OK {
		t.Fatalf("codes %d %d: %s %s", raw.code, closed.code, raw.stderr, closed.stderr)
	}
	// the raw walk reaches d straight from a and leaves c half a metre out
	if !strings.Contains(raw.stdout, "d        10.000   0.000   0.000") {
		t.Errorf("raw\n%s", raw.stdout)
	}
	if raw.stdout == closed.stdout {
		t.Error("closing the loop changed nothing")
	}
	if !strings.Contains(closed.stdout, "a         0.000   0.000   0.000") {
		t.Errorf("the fix moved\n%s", closed.stdout)
	}
	if strings.Contains(closed.stdout, "-0.000") {
		t.Errorf("a negative zero was printed\n%s", closed.stdout)
	}
}

func TestReduceMoved(t *testing.T) {
	r := run(t, square, "reduce", "-moved", "-")
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if !strings.HasSuffix(lines[0], "height  moved") || !strings.HasSuffix(lines[1], "0.000") {
		t.Errorf("moved\n%s", r.stdout)
	}
	if strings.HasSuffix(lines[3], " 0.000") {
		t.Errorf("c was not moved\n%s", r.stdout)
	}
	r = run(t, square, "reduce", "-moved", "-raw", "-")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "cannot be used with -raw") {
		t.Errorf("-moved -raw gave %+v", r)
	}
}

func TestHelpForACommand(t *testing.T) {
	r := run(t, "", "help", "loops")
	if r.code != cli.OK || !strings.HasPrefix(r.stdout, "usage: clinoline loops [-limit percent]") {
		t.Errorf("help loops gave %+v", r)
	}
	if !strings.Contains(r.stdout, "List the loops, worst closure first.") || !strings.Contains(r.stdout, "-limit percent") {
		t.Errorf("help loops\n%s", r.stdout)
	}
	r = run(t, "", "help", "survey")
	if r.code != cli.Usage || !strings.Contains(r.stderr, `no help for "survey"`) {
		t.Errorf("help survey gave %+v", r)
	}
	for _, name := range []string{"reduce", "stats", "blunders", "history", "plan", "elevation", "export"} {
		r := run(t, "", "help", name)
		if r.code != cli.OK || !strings.Contains(r.stdout, "options:") {
			t.Errorf("help %s gave %+v", name, r)
		}
	}
}

func TestIncludeFromTheCommandLine(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "parts"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"cave.svy":          "fix a 0 0 0\ninclude parts/one.svy\n",
		"parts/one.svy":     "a b 10 0 0\n",
		"parts/missing.svy": "include nowhere.svy\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := run(t, "", "reduce", filepath.Join(dir, "cave.svy"))
	if r.code != cli.OK || !strings.Contains(r.stdout, "b        0.000  10.000") {
		t.Errorf("include gave %+v", r)
	}
	r = run(t, "", "reduce", filepath.Join(dir, "parts", "missing.svy"))
	if r.code != cli.Problems || !strings.Contains(r.stderr, "missing.svy:1:9: cannot read nowhere.svy") {
		t.Errorf("missing include gave %+v", r)
	}
}

func TestEveryProblemOnItsOwnLine(t *testing.T) {
	r := run(t, "a b x 0 0\nb c 1 400 0\n", "reduce", "-")
	want := "clinoline reduce: stdin:1:5: length \"x\": unexpected 'x'\nclinoline reduce: stdin:2:7: bearing \"400\" is more than a full circle\n"
	if r.code != cli.Problems || r.stderr != want {
		t.Errorf("got %d\n%s\nwant\n%s", r.code, r.stderr, want)
	}
}

func TestNoNegativeZerosInSignedColumns(t *testing.T) {
	// the loop closes exactly east and up, so those columns must read +0
	r := run(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc d 10.5 180 0\nd a 10 270 0\n", "loops", "-")
	if strings.Contains(r.stdout, "-0.000") || !strings.Contains(r.stdout, "+0.000  -0.500  +0.000") {
		t.Errorf("loops\n%s", r.stdout)
	}
}

func TestLongTraversesCountTheirLegs(t *testing.T) {
	src := "fix a 0 0 0\na p 5 0 0\np p2 5 0 0\np2 b 10 90 0\na q 10 90 0\nq b 10 0 0\na r 7.0710678 45 0\nr b 7.0710678 45 0\n"
	r := run(t, src, "blunders", "-all", "-")
	if !strings.Contains(r.stdout, "a to b, 3 legs") || !strings.Contains(r.stdout, "a to b by q") {
		t.Errorf("blunders\n%s", r.stdout)
	}
}

func TestReduceUnitsAndOrder(t *testing.T) {
	src := "fix a 0 0 0\na c 30.48 0 0\nc b 10 - DOWN\n"
	r := run(t, src, "reduce", "-units", "feet", "-")
	if !strings.Contains(r.stdout, "c        0.000  100.000    0.000") {
		t.Errorf("feet\n%s", r.stdout)
	}
	r = run(t, src, "reduce", "-units", "yards", "-")
	if !strings.Contains(r.stdout, "33.333") {
		t.Errorf("yards\n%s", r.stdout)
	}
	r = run(t, src, "reduce", "-sort", "name", "-")
	if names := firstColumn(r.stdout); names != "a b c" {
		t.Errorf("by name %q", names)
	}
	r = run(t, src, "reduce", "-sort", "height", "-")
	if names := firstColumn(r.stdout); names != "a c b" && names != "c a b" {
		t.Errorf("by height %q", names)
	}
	r = run(t, square, "reduce", "-moved", "-sort", "moved", "-")
	if names := firstColumn(r.stdout); !strings.HasPrefix(names, "c d") {
		t.Errorf("by moved %q", names)
	}
	for _, args := range [][]string{
		{"reduce", "-units", "chains", "-"},
		{"reduce", "-sort", "moved", "-"},
		{"reduce", "-sort", "age", "-"},
	} {
		if r := run(t, src, args...); r.code != cli.Usage {
			t.Errorf("%v gave %+v", args, r)
		}
	}
}

// firstColumn is the station names of a reduce table, header left out.
func firstColumn(out string) string {
	var names []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
		names = append(names, strings.Fields(l)[0])
	}
	return strings.Join(names, " ")
}
