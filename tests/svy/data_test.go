package svy_test

import (
	"testing"

	"github.com/craftbyte-dev/clinoline/svy"
)

func TestDataReordersFields(t *testing.T) {
	root := parse(t, `
data normal from to compass clino tape
a b 041.5 -5 12.4
data normal ignore to from tape ignore compass clino
17 c b 3.5 x 270 +2
data normal
c d 1 2 3
`)
	l := root.Legs[0]
	if l.From != "a" || l.To != "b" || l.Fore.Tape != 12.4 || l.Fore.Compass != 41.5 || l.Fore.Clino.Degrees != -5 {
		t.Errorf("reordered leg %+v", l)
	}
	l = root.Legs[1]
	if l.From != "b" || l.To != "c" || l.Fore.Tape != 3.5 || l.Fore.Compass != 270 || l.Fore.Clino.Degrees != 2 {
		t.Errorf("leg with ignored fields %+v", l)
	}
	if o := root.Legs[2].Settings.Order; len(o.Columns) != 5 || o.Columns[0] != svy.ColFrom {
		t.Errorf("data normal did not reset: %+v", o)
	}
}

func TestDataNamesTheExpectedFields(t *testing.T) {
	parseErr(t, "data normal from to compass clino tape\na b 1 2\n", 2, 1, "from, to, compass, clino, tape, found 4 words")
}

func TestFlags(t *testing.T) {
	root := parse(t, `
a b 10 0 0
flags duplicate
b c 10 0 0
flags surface splay
c d 10 0 0
flags none
d e 10 0 0
`)
	want := []svy.Flags{0, svy.Duplicate, svy.Surface | svy.Splay, 0}
	for i, l := range root.Legs {
		if l.Flags != want[i] {
			t.Errorf("leg %d flags %v, want %v", i, l.Flags, want[i])
		}
	}
	if got := (svy.Splay | svy.Duplicate | svy.Surface).String(); got != "splay duplicate surface" {
		t.Errorf("String = %q", got)
	}
	if got := svy.Flags(0).String(); got != "none" {
		t.Errorf("String = %q", got)
	}
}

func TestAnonymousSplays(t *testing.T) {
	root := parse(t, `
a b 10 0 0
b - 2.1 90 0
b - 1.9 270 0
survey s
  x - 1 0 0
end
`)
	legs := root.AllLegs()
	if legs[1].To != "~1" || legs[2].To != "~2" || legs[3].To != "s.~3" {
		t.Errorf("splay names %q %q %q", legs[1].To, legs[2].To, legs[3].To)
	}
	for _, l := range []*svy.Leg{legs[1], legs[2], legs[3]} {
		if l.Flags&svy.Splay == 0 || !svy.Anonymous(l.To) {
			t.Errorf("%s is not an anonymous splay", l.To)
		}
	}
	if legs[0].Flags != 0 || svy.Anonymous(legs[0].To) {
		t.Errorf("ordinary leg %+v", legs[0])
	}
	if len(legs) != 4 {
		t.Fatalf("%d legs", len(legs))
	}
}

func TestQuotedHyphenIsNotASplay(t *testing.T) {
	parseErr(t, "a \"-\" 1 0 0\n", 1, 3, "not a station name")
}

func TestDataAndFlagsProblems(t *testing.T) {
	parseErr(t, "data\n", 1, 1, "takes a style")
	parseErr(t, "data topofil from to\n", 1, 6, "unknown data style")
	parseErr(t, "data normal from to tape compass depth\n", 1, 34, "unknown field")
	parseErr(t, "data normal from to tape tape compass clino\n", 1, 26, "given twice")
	parseErr(t, "data normal from to tape compass\n", 1, 1, "needs the clino field")
	parseErr(t, "flags\n", 1, 1, "takes none")
	parseErr(t, "flags none splay\n", 1, 7, "cannot be mixed")
	parseErr(t, "flags splay none\n", 1, 13, "cannot be mixed")
	parseErr(t, "flags hidden\n", 1, 7, "unknown flag")
	parseErr(t, "a - 1 0\n", 1, 1, "found 4 words")
}

func TestColumnNames(t *testing.T) {
	if svy.ColIgnore.String() != "ignore" || svy.ColTape.String() != "tape" {
		t.Error("column names")
	}
}
