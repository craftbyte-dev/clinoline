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
