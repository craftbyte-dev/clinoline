package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const markedFile = `
fix top 0 0 300
top a 20 - DOWN
a b 30 90 0
mark entrance top
mark lead a "crawl going north"
mark sump b
mark lead zz
`

func TestLeads(t *testing.T) {
	r := run(t, markedFile, "leads", "-")
	if r.code != cli.OK {
		t.Fatalf("code %d %s", r.code, r.stderr)
	}
	lines := strings.Split(strings.TrimSpace(r.stdout), "\n")
	if len(lines) != 5 || !strings.HasPrefix(lines[1], "lead  a        20.0 m") || !strings.Contains(lines[1], "crawl going north  stdin:6:1") {
		t.Errorf("leads\n%s", r.stdout)
	}
	if lines[4] != "2 open leads" {
		t.Errorf("count %q", lines[4])
	}
	if !strings.Contains(r.stderr, "stdin:8:1: mark for zz, which no leg reaches") {
		t.Errorf("warning %q", r.stderr)
	}
	r = run(t, markedFile, "leads", "-kind", "sump", "-")
	if !strings.Contains(r.stdout, "1 open lead\n") || strings.Contains(r.stdout, "crawl") {
		t.Errorf("sumps\n%s", r.stdout)
	}
	r = run(t, "a b 1 0 0\nmark lead b\n", "leads", "-")
	if !strings.Contains(r.stdout, "lead  b            -") {
		t.Errorf("no entrance\n%s", r.stdout)
	}
	r = run(t, "a b 1 0 0\n", "leads", "-")
	if r.stdout != "no open leads\n" {
		t.Errorf("none %q", r.stdout)
	}
	r = run(t, "a b x 0 0\n", "leads", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file %d", r.code)
	}
}
