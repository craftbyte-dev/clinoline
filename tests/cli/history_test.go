package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const tripsFile = `
survey entrance
  date 2024-08-10
  team "A. Rees" tape
  team "M. Kerr" book
  a b 10 0 0
  b c 20 90 0
end
survey streamway
  date 2025-02-14
  team "M. Kerr" instruments
  /entrance.c 1 30 0 0
end
`

func TestHistory(t *testing.T) {
	r := run(t, tripsFile, "history", "-")
	want := "" +
		"year  surveys  length\n" +
		"2024        1  30.0 m\n" +
		"2025        1  30.0 m\n" +
		"\n" +
		"surveyor  surveys  length\n" +
		"M. Kerr         2  60.0 m\n" +
		"A. Rees         1  30.0 m\n"
	if r.code != cli.OK || r.stdout != want {
		t.Errorf("history gave %d\n%s\nwant\n%s", r.code, r.stdout, want)
	}
}

func TestHistoryTrips(t *testing.T) {
	r := run(t, tripsFile, "history", "-trips", "-")
	if !strings.Contains(r.stdout, "entrance   2024-08-10     2  30.0 m  A. Rees, M. Kerr") {
		t.Errorf("trips\n%s", r.stdout)
	}
	r = run(t, "a b 1 0 0\n", "history", "-")
	if strings.Contains(r.stdout, "surveyor") || !strings.Contains(r.stdout, "undated") {
		t.Errorf("no team\n%s", r.stdout)
	}
	r = run(t, "", "history", "-")
	if !strings.Contains(r.stdout, "no legs") {
		t.Errorf("empty\n%s", r.stdout)
	}
	r = run(t, "a b x 0 0\n", "history", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
}
