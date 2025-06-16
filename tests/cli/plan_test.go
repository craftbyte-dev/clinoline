package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const walled = `
survey upper
  fix a 0 0 0
  a b 10 0 0
  b - 2 90 0
  walls a 1 1 1 1
  walls b 1 1 1 1
  walls nowhere 1 1 1 1
end
`

func TestPlanToStdout(t *testing.T) {
	r := run(t, walled, "plan", "-names", "-")
	if r.code != cli.OK {
		t.Fatalf("code %d: %s", r.code, r.stderr)
	}
	if !strings.HasPrefix(r.stdout, "<svg ") || !strings.Contains(r.stdout, "<title>upper</title>") || !strings.Contains(r.stdout, "<polygon") {
		t.Errorf("drawing\n%s", r.stdout)
	}
	if !strings.Contains(r.stdout, ">upper.a</text>") || strings.Contains(r.stdout, `class="splay"`) {
		t.Errorf("names or splays\n%s", r.stdout)
	}
	if !strings.Contains(r.stderr, "warning: stdin:8:3: walls for upper.nowhere, which no leg reaches") {
		t.Errorf("warnings %q", r.stderr)
	}
}

func TestPlanToFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "plan.svg")
	r := run(t, walled, "plan", "-o", out, "-walls=false", "-splays", "-width", "500", "-")
	if r.code != cli.OK || r.stdout != "" || !strings.Contains(r.stderr, "wrote "+out) {
		t.Fatalf("gave %+v", r)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	if strings.Contains(doc, "<polygon") || !strings.Contains(doc, `class="splay"`) || !strings.Contains(doc, `width="500"`) {
		t.Errorf("file\n%s", doc)
	}
}

func TestPlanProblems(t *testing.T) {
	r := run(t, walled, "plan", "-o", "plan.png", "-")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "should end in .svg") {
		t.Errorf("png gave %+v", r)
	}
	r = run(t, walled, "plan", "-o", filepath.Join(t.TempDir(), "missing", "plan.svg"), "-")
	if r.code != cli.Problems {
		t.Errorf("unwritable gave %+v", r)
	}
	r = run(t, "a b x 0 0\n", "plan", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
	r = run(t, "a b 1 0 0\nsurvey s\nend\n", "plan", "-")
	if !strings.Contains(r.stdout, "<title></title>") {
		t.Errorf("untitled\n%s", r.stdout)
	}
}

func TestPlanDepth(t *testing.T) {
	r := run(t, walled, "plan", "-depth", "-")
	if r.code != cli.OK || !strings.Contains(r.stdout, "stroke:hsl(") {
		t.Errorf("plan -depth gave %d\n%s", r.code, r.stdout)
	}
}
