package svy_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/svy"
)

const tol = 1e-9

func parse(t *testing.T, src string) *svy.Survey {
	t.Helper()
	s, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// parseErr parses src expecting a problem at line:col whose message holds want.
func parseErr(t *testing.T, src string, line, col int, want string) {
	t.Helper()
	_, err := svy.Parse("t.svy", src)
	var e *svy.Error
	if !errors.As(err, &e) {
		t.Fatalf("parsing %q gave %v", src, err)
	}
	if e.Pos.Line != line || e.Pos.Col != col || !strings.Contains(e.Msg, want) {
		t.Errorf("parsing %q gave %v, want %d:%d %q", src, err, line, col, want)
	}
}

func TestParseRowsAndNesting(t *testing.T) {
	src := `
fix A0 451203.20 5402311.70 812.4
A0 A1 10 0 0
survey upper
  1 2 5.0 090 +10
  survey inner
    x y 3 180 -5
  end inner
end
`
	root := parse(t, src)
	if root.Name != "" || len(root.Legs) != 1 || len(root.Surveys) != 1 {
		t.Fatalf("root %+v", root)
	}
	upper := root.Surveys[0]
	if upper.Name != "upper" || upper.Prefix() != "upper." || upper.Pos.Line != 4 {
		t.Errorf("upper %+v", upper)
	}
	inner := upper.Surveys[0]
	if inner.Prefix() != "upper.inner." || strings.Join(inner.Path, "/") != "upper/inner" {
		t.Errorf("inner %+v", inner)
	}
	legs := root.AllLegs()
	if len(legs) != 3 {
		t.Fatalf("%d legs", len(legs))
	}
	names := []string{legs[0].From, legs[0].To, legs[1].From, legs[1].To, legs[2].From, legs[2].To}
	if got := strings.Join(names, " "); got != "A0 A1 upper.1 upper.2 upper.inner.x upper.inner.y" {
		t.Errorf("stations %s", got)
	}
	if f := root.Fixes[0]; f.Station != "A0" || f.At != (geom.Vec3{E: 451203.2, N: 5402311.7, Z: 812.4}) || f.Pos.Line != 2 {
		t.Errorf("fix %+v", f)
	}
	visited := 0
	root.Walk(func(*svy.Survey) { visited++ })
	if visited != 3 {
		t.Errorf("walked %d surveys", visited)
	}
}

func TestParseReadings(t *testing.T) {
	root := parse(t, "a b 12.40 041.5 -05.0\nb c 4 - DOWN\nc d 2 N10W 0\n")
	l := root.Legs[0]
	if l.Fore.Tape != 12.4 || l.Fore.Compass != 41.5 || l.Fore.Clino.Degrees != -5 || l.Back != nil || l.Pos.Line != 1 {
		t.Errorf("first leg %+v", l)
	}
	if l := root.Legs[1]; l.Fore.HasCompass || l.Fore.Clino.Plumb != measure.PlumbDown {
		t.Errorf("plumbed leg %+v", l.Fore)
	}
	if l := root.Legs[2]; math.Abs(l.Fore.Compass-350) > tol {
		t.Errorf("quadrant leg %+v", l.Fore)
	}
}

func TestParseBacksights(t *testing.T) {
	root := parse(t, "a b 10 040/221 -5/+6\nb c 6 -/- UP/DOWN\nc d 3 10 5/-5\n")
	l := root.Legs[0]
	if l.Back == nil || l.Back.Compass != 221 || l.Back.Clino.Degrees != 6 || l.Back.Tape != 10 {
		t.Fatalf("back %+v", l.Back)
	}
	v, b, err := l.Reduce()
	if err != nil || b.Exceeds {
		t.Fatalf("reduce %v %+v %v", v, b, err)
	}
	if math.Abs(v.Bearing()-40.5) > 1e-9 || math.Abs(v.Inclination()+5.5) > 1e-9 {
		t.Errorf("merged leg points %v at %v", v.Bearing(), v.Inclination())
	}
	if l := root.Legs[1]; l.Back == nil || l.Back.Clino.Plumb != measure.PlumbDown {
		t.Errorf("plumbed back %+v", l.Back)
	}
	if l := root.Legs[2]; l.Back == nil || l.Back.HasCompass {
		t.Errorf("clino only back %+v", l.Back)
	}
}

func TestReduceUsesDeclination(t *testing.T) {
	root := parse(t, "a b 10 0 0\n")
	l := root.Legs[0]
	turned := *l.Settings
	turned.Declination = 90
	l.Settings = &turned
	v, _, err := l.Reduce()
	if err != nil || !v.Near(geom.Vec3{E: 10}, 1e-9) {
		t.Errorf("got %v %v", v, err)
	}
}

func TestParseProblems(t *testing.T) {
	parseErr(t, "survey\n", 1, 1, "one name")
	parseErr(t, "survey a.b\n", 1, 8, "not a survey name")
	parseErr(t, "survey a\nend\nsurvey a\nend\n", 3, 8, "already defined at 1:8")
	parseErr(t, "end\n", 1, 1, "no survey")
	parseErr(t, "survey a\nend b\n", 2, 5, "does not match")
	parseErr(t, "survey a\nend a x\n", 2, 7, "at most")
	parseErr(t, "survey a\n a b 1 2 3\n", 1, 1, "not ended")
	parseErr(t, "fix a 1 2\n", 1, 1, "east, north and height")
	parseErr(t, "fix a 1 x 3\n", 1, 9, "not a coordinate")
	parseErr(t, "fix a 1 NaN 3\n", 1, 9, "not a coordinate")
	parseErr(t, "fix a 1 2 1e9\n", 1, 11, "not a coordinate")
	parseErr(t, "fix a! 1 2 3\n", 1, 5, "not a station name")
	parseErr(t, "a b 1 2\n", 1, 1, "found 4 words")
	parseErr(t, "a* b 1 2 3\n", 1, 1, "not a station name")
	parseErr(t, "a b.. 1 2 3\n", 1, 3, "not a station name")
	parseErr(t, "a a 1 2 3\n", 1, 3, "to itself")
	parseErr(t, "a b x 2 3\n", 1, 5, "length")
	parseErr(t, "a b 1 400 3\n", 1, 7, "full circle")
	parseErr(t, "a b 1 2 95\n", 1, 9, "steeper")
	parseErr(t, "a b 1 - 5\n", 1, 7, "only a vertical leg")
	parseErr(t, "a b 1 10/20/30 5\n", 1, 7, "more than one slash")
	parseErr(t, "a b 1 10/ 5\n", 1, 7, "each side")
	parseErr(t, "a b 1 10/190 5/x\n", 1, 16, "clino")
	parseErr(t, "a b 1 10/190 5\n", 1, 14, "back clino too")
	parseErr(t, "a b 1 10/400 5/5\n", 1, 10, "full circle")
	parseErr(t, "a b 1 10 5/5/5\n", 1, 10, "more than one slash")
	parseErr(t, "survey \"\"\n", 1, 8, "not a survey name")
	parseErr(t, "a - 1 10 5\n", 1, 3, "not a station name")
	parseErr(t, "a b 1 \"10 5\n", 1, 7, "not closed")
}
