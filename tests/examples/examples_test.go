// Package examples_test runs every command over the example surveys, so
// the examples stay working as the tools change.
package examples_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

var (
	cave   = filepath.Join("..", "..", "examples", "blackmoss", "blackmoss.svy")
	course = filepath.Join("..", "..", "examples", "course.svy")
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut strings.Builder
	code := cli.Run(args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestEveryCommandRunsCleanly(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"check", cave},
		{"reduce", cave},
		{"reduce", "-moved", cave},
		{"loops", "-limit", "1", cave},
		{"stats", cave},
		{"blunders", cave},
		{"history", "-trips", cave},
		{"leads", cave},
		{"plan", "-names", "-o", filepath.Join(dir, "plan.svg"), cave},
		{"elevation", "-o", filepath.Join(dir, "elevation.svg"), cave},
		{"export", "-o", filepath.Join(dir, "cave.dxf"), cave},
		{"export", "-format", "csv", cave},
		{"calib", course},
		{"diff", cave, cave},
	}
	for _, args := range cases {
		code, _, stderr := run(t, args...)
		if code != cli.OK {
			t.Errorf("%v exited %d: %s", args, code, stderr)
		}
	}
	for _, name := range []string{"plan.svg", "elevation.svg", "cave.dxf"} {
		if st, err := os.Stat(filepath.Join(dir, name)); err != nil || st.Size() < 1000 {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestTheCaveClosesWell(t *testing.T) {
	_, out, _ := run(t, "loops", "-json", cave)
	var loops []struct {
		Percent float64
		Legs    int
	}
	if err := json.Unmarshal([]byte(out), &loops); err != nil {
		t.Fatal(err)
	}
	if len(loops) != 3 {
		t.Fatalf("%d loops", len(loops))
	}
	for _, l := range loops {
		if l.Percent > 1 {
			t.Errorf("a loop of %d legs misses by %v%%", l.Legs, l.Percent)
		}
	}
}

func TestTheCavesFigures(t *testing.T) {
	_, out, _ := run(t, "stats", "-json", cave)
	var s struct {
		Length, Depth, Surface, Duplicate float64
		Stations, Fixes                   int
		Highest                           string
	}
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatal(err)
	}
	if s.Length < 250 || s.Length > 300 || s.Depth < 40 || s.Depth > 50 || s.Surface == 0 || s.Duplicate == 0 {
		t.Errorf("figures %+v", s)
	}
	if s.Fixes != 1 || s.Highest != "entrance.e0" {
		t.Errorf("figures %+v", s)
	}
	_, out, _ = run(t, "leads", cave)
	if !strings.Contains(out, "4 open leads") || !strings.HasPrefix(strings.Split(out, "\n")[1], "sump") {
		t.Errorf("leads\n%s", out)
	}
}

func TestTheCourseFindsThePlantedErrors(t *testing.T) {
	// the course was laid out with the compass reading 1.2 high and the
	// clino 0.4 low
	_, out, _ := run(t, "calib", course)
	zero := func(name string) float64 {
		m := regexp.MustCompile(`calibrate ` + name + ` zero (-?[0-9.]+)`).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no %s line in\n%s", name, out)
		}
		v, _ := strconv.ParseFloat(m[1], 64)
		return v
	}
	if c := zero("compass"); c < 1 || c > 1.5 {
		t.Errorf("compass zero %v", c)
	}
	if c := zero("clino"); c > -0.2 || c < -0.7 {
		t.Errorf("clino zero %v", c)
	}
}

func TestPositionsAreInTheGridOfTheFix(t *testing.T) {
	_, out, _ := run(t, "export", "-format", "csv", cave)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for _, l := range lines[1:] {
		f := strings.Split(l, ",")
		e, _ := strconv.ParseFloat(f[1], 64)
		n, _ := strconv.ParseFloat(f[2], 64)
		if e < 412400 || e > 412700 || n < 318000 || n > 318300 {
			t.Errorf("%s is far from the entrance: %s", f[0], l)
		}
	}
}
