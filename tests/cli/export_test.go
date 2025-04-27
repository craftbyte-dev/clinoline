package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

func TestExport(t *testing.T) {
	r := run(t, "fix a 0 0 0\na b 10 0 0\n", "export", "-format", "csv", "-")
	if r.code != cli.OK || !strings.HasPrefix(r.stdout, "station,east,north,height,fixed,also\na,0.000,") {
		t.Errorf("csv gave %+v", r)
	}
	r = run(t, "fix a 0 0 0\na b 10 0 0\n", "export", "-format", "DXF", "-names=false", "-")
	if r.code != cli.OK || !strings.Contains(r.stdout, "LINE") || strings.Contains(r.stdout, "TEXT") {
		t.Errorf("dxf gave %+v", r)
	}
	out := filepath.Join(t.TempDir(), "cave.dxf")
	r = run(t, "fix a 0 0 0\na b 10 0 0\n", "export", "-o", out, "-")
	b, err := os.ReadFile(out)
	if err != nil || r.code != cli.OK || !strings.HasSuffix(string(b), "0\nEOF\n") {
		t.Errorf("dxf to a file gave %+v, %v", r, err)
	}
}

func TestExportProblems(t *testing.T) {
	r := run(t, "a b 1 0 0\n", "export", "-")
	if r.code != cli.Usage || !strings.Contains(r.stderr, `cannot export as ""`) {
		t.Errorf("no format gave %+v", r)
	}
	r = run(t, "a b 1 0 0\n", "export", "-o", "cave.kml", "-")
	if r.code != cli.Usage || !strings.Contains(r.stderr, `"kml"`) {
		t.Errorf("kml gave %+v", r)
	}
	r = run(t, "a b x 0 0\n", "export", "-format", "csv", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
}
