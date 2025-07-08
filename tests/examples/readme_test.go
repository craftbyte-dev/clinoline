package examples_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

// readmeSurvey is the survey shown in the README, cut out of its fenced
// block, so the example a reader copies is one that works.
func readmeSurvey(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(b), "## The file format")
	if !ok {
		t.Fatal("the README has no file format section")
	}
	parts := strings.SplitN(after, "```", 3)
	if len(parts) < 3 {
		t.Fatal("the file format section has no example")
	}
	return parts[1]
}

func TestTheReadmeExampleWorks(t *testing.T) {
	src := readmeSurvey(t)
	for _, want := range []string{"survey entrance", "walls", "mark lead", "/"} {
		if !strings.Contains(src, want) {
			t.Errorf("the README example no longer shows %q", want)
		}
	}
	path := filepath.Join(t.TempDir(), "readme.svy")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"check", path}, {"reduce", path}, {"leads", path}} {
		code, out, stderr := run(t, args...)
		if code != cli.OK {
			t.Errorf("%v on the README example exited %d: %s%s", args[0], code, out, stderr)
		}
	}
	_, out, _ := run(t, "leads", path)
	if !strings.Contains(out, "draughting crawl") {
		t.Errorf("leads\n%s", out)
	}
}

func TestTheReadmeListsEveryCommand(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, help, _ := run(t, "help")
	for _, line := range strings.Split(help, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || !strings.HasPrefix(line, "  ") || f[0] == "version" {
			continue
		}
		if !strings.Contains(string(b), "| `"+f[0]+"` |") {
			t.Errorf("the README's table has no row for %s", f[0])
		}
	}
}
