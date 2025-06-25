package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/cli"
)

const shaft = `
fix top 0 0 300
top a 30 - DOWN
a b 40 90 0
b c 25 - DOWN
c d 30 0 0
a - 2 270 0
flags duplicate
a b 40 90 0
flags surface
top z 12 180 0
`

func TestStats(t *testing.T) {
	r := run(t, shaft, "stats", "-")
	if r.code != cli.OK {
		t.Fatalf("code %d: %s", r.code, r.stderr)
	}
	want := []string{
		"surveyed length  125.0 m, 70.0 m in plan",
		"legs             4, and 1 leg of splays (2.0 m)",
		"duplicate        40.0 m left out",
		"surface          12.0 m left out",
		"stations         6, 1 fixed",
		"loops            1",
		"depth            55.0 m, from top at 300.0 m to ",
		"extent           58.0 m, between z and d",
		"plan box         40.0 m east by 42.0 m north",
		"longest leg      40.0 m, a to b",
	}
	for _, w := range want {
		if !strings.Contains(r.stdout, w) {
			t.Errorf("missing %q in\n%s", w, r.stdout)
		}
	}
}

func TestStatsInFeet(t *testing.T) {
	r := run(t, "a b 30.48 0 0\n", "stats", "-units", "feet", "-")
	if !strings.Contains(r.stdout, "surveyed length  100.0 ft, 100.0 ft in plan") {
		t.Errorf("feet\n%s", r.stdout)
	}
	if strings.Contains(r.stdout, "duplicate") || strings.Contains(r.stdout, "surface") {
		t.Errorf("empty lines shown\n%s", r.stdout)
	}
	r = run(t, "a b 9.144 0 0\n", "stats", "-units", "yards", "-")
	if !strings.Contains(r.stdout, "10.0 yd") {
		t.Errorf("yards\n%s", r.stdout)
	}
	r = run(t, "a b 1 0 0\n", "stats", "-units", "chains", "-")
	if r.code != cli.Usage || !strings.Contains(r.stderr, "unknown length unit") {
		t.Errorf("chains gave %+v", r)
	}
}

func TestStatsOfNothing(t *testing.T) {
	r := run(t, "# no legs yet\n", "stats", "-")
	if r.code != cli.OK || !strings.Contains(r.stdout, "stations         0, 0 fixed") || strings.Contains(r.stdout, "depth") {
		t.Errorf("empty file\n%s", r.stdout)
	}
	r = run(t, "a b x 0 0\n", "stats", "-")
	if r.code != cli.Problems {
		t.Errorf("bad file gave %d", r.code)
	}
}

func TestStatsVolume(t *testing.T) {
	src := "a b 10 0 0\nb c 10 0 0\nwalls a 1 1 1 1\nwalls b 1 1 1 1\nwalls c 2 2 2 2\n"
	r := run(t, src, "stats", "-")
	if !strings.Contains(r.stdout, "volume           about 110 m3 from 2 legs (20.0 m) with walls at both ends; most at b to c") {
		t.Errorf("volume\n%s", r.stdout)
	}
	r = run(t, src, "stats", "-units", "feet", "-")
	if !strings.Contains(r.stdout, "about 3883 ft3") {
		t.Errorf("volume in feet\n%s", r.stdout)
	}
	r = run(t, src, "stats", "-json", "-")
	if !strings.Contains(r.stdout, `"volume": 109.956`) || !strings.Contains(r.stdout, `"volume_legs": 2`) {
		t.Errorf("json\n%s", r.stdout)
	}
	if r := run(t, "a b 1 0 0\n", "stats", "-"); strings.Contains(r.stdout, "volume") {
		t.Errorf("no walls\n%s", r.stdout)
	}
}

func TestStatsBySurvey(t *testing.T) {
	src := "fix a 0 0 100\nsurvey up\n /a b 10 0 0\nend\nsurvey down\n /up.b c 20 - DOWN\nend\n"
	r := run(t, src, "stats", "-by", "survey", "-")
	want := "" +
		"survey  legs  length    top  bottom\n" +
		"up         1  10.0 m  100.0   100.0\n" +
		"down       1  20.0 m  100.0    80.0\n"
	if r.code != cli.OK || r.stdout != want {
		t.Errorf("by survey gave %d\n%s\nwant\n%s", r.code, r.stdout, want)
	}
	r = run(t, src, "stats", "-by", "survey", "-units", "feet", "-")
	if !strings.Contains(r.stdout, "65.6 ft") {
		t.Errorf("in feet\n%s", r.stdout)
	}
	r = run(t, src, "stats", "-by", "year", "-")
	if r.code != cli.Usage {
		t.Errorf("by year gave %d", r.code)
	}
}
