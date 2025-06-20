package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

func TestElevationCommand(t *testing.T) {
	src := walled + "extend left upper.b\nextend left upper.zz\n"
	r := run(t, src, "elevation", "-names", "-")
	if r.code != cli.OK || !strings.HasPrefix(r.stdout, "<svg ") || !strings.Contains(r.stdout, ">upper.b</text>") {
		t.Errorf("elevation gave %d\n%s\n%s", r.code, r.stdout, r.stderr)
	}
	if !strings.Contains(r.stderr, "walls for upper.nowhere") || !strings.Contains(r.stderr, "extend for upper.zz") {
		t.Errorf("warnings %q", r.stderr)
	}
	out := filepath.Join(t.TempDir(), "e.SVG")
	r = run(t, src, "elevation", "-o", out, "-walls=false", "-splays", "-")
	if b, err := os.ReadFile(out); err != nil || r.code != cli.OK || !strings.Contains(string(b), `class="splay"`) {
		t.Errorf("to a file gave %+v, %v", r, err)
	}
	r = run(t, src, "elevation", "-o", "e.pdf", "-")
	if r.code != cli.Usage {
		t.Errorf("pdf gave %d", r.code)
	}
	r = run(t, "a b x 0 0\n", "elevation", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
}

func TestProjectedElevationCommand(t *testing.T) {
	src := walled + "extend left upper.b\n"
	r := run(t, src, "elevation", "-facing", "N90E", "-")
	if r.code != cli.OK || !strings.HasPrefix(r.stdout, "<svg ") || !strings.Contains(r.stderr, "does not use the extend lines") {
		t.Errorf("projected gave %d %q", r.code, r.stderr)
	}
	r = run(t, walled, "elevation", "-facing", "east", "-")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "bearing") {
		t.Errorf("a bad bearing gave %+v", r)
	}
	r = run(t, walled, "elevation", "-facing", "45", "-")
	if r.code != cli.OK || strings.Contains(r.stderr, "extend lines") {
		t.Errorf("without extend lines gave %+v", r)
	}
}
