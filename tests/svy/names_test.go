package svy_test

import (
	"strings"
	"testing"
)

func TestEquateQualifiesNames(t *testing.T) {
	root := parse(t, `
survey upper
  1 2 5 0 0
  survey lower
    1 2 5 90 0
  end
  equate 2 lower.1
end
equate upper.lower.2 upper.1 entrance
`)
	upper := root.Surveys[0]
	if len(upper.Equates) != 1 {
		t.Fatalf("upper has %d equates", len(upper.Equates))
	}
	e := upper.Equates[0]
	if got := strings.Join(e.Stations, " "); got != "upper.2 upper.lower.1" || e.Pos.Line != 7 {
		t.Errorf("upper equate %q at %v", got, e.Pos)
	}
	if got := strings.Join(root.Equates[0].Stations, " "); got != "upper.lower.2 upper.1 entrance" {
		t.Errorf("root equate %q", got)
	}
}

func TestAbsoluteNames(t *testing.T) {
	root := parse(t, `
A0 A1 10 0 0
survey upper
  /A1 1 5 0 0
  1 /upper.2 4 0 0
  equate 2 /A0
  fix /A9 1 2 3
end
`)
	legs := root.Surveys[0].Legs
	if legs[0].From != "A1" || legs[0].To != "upper.1" {
		t.Errorf("first leg %s to %s", legs[0].From, legs[0].To)
	}
	if legs[1].To != "upper.2" {
		t.Errorf("second leg ends at %s", legs[1].To)
	}
	if got := strings.Join(root.Surveys[0].Equates[0].Stations, " "); got != "upper.2 A0" {
		t.Errorf("equate %q", got)
	}
	if f := root.Surveys[0].Fixes[0]; f.Station != "A9" {
		t.Errorf("fix %s", f.Station)
	}
}

func TestNameProblems(t *testing.T) {
	parseErr(t, "equate a\n", 1, 1, "two or more")
	parseErr(t, "equate a b a\n", 1, 12, "named twice")
	parseErr(t, "survey s\n equate a /s.a\nend\n", 2, 11, "named twice")
	parseErr(t, "equate a b!\n", 1, 10, "not a station name")
	parseErr(t, "/ b 1 0 0\n", 1, 1, "not a station name")
	parseErr(t, "//a b 1 0 0\n", 1, 1, "not a station name")
	parseErr(t, "a /a.b. 1 0 0\n", 1, 3, "not a station name")
	parseErr(t, "survey s\n x /s.x 1 0 0\nend\n", 2, 4, "to itself")
}

func TestStationCharacters(t *testing.T) {
	root := parse(t, "A_1 b-2 1 0 0\nb-2 C3.x 1 0 0\n")
	if root.Legs[0].From != "A_1" || root.Legs[1].To != "C3.x" {
		t.Errorf("legs %+v %+v", root.Legs[0], root.Legs[1])
	}
	for _, bad := range []string{"a b", "é", "a+b", "a,b"} {
		src := "\"" + bad + "\" z 1 0 0\n"
		parseErr(t, src, 1, 1, "not a station name")
	}
}
