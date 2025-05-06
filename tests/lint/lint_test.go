package lint_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/lint"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

func check(t *testing.T, src string, opt lint.Options) []string {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	issues, err := lint.Check(root, n, opt)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, i := range issues {
		out = append(out, i.String())
	}
	return out
}

func has(t *testing.T, got []string, want string) {
	t.Helper()
	for _, g := range got {
		if strings.Contains(g, want) {
			return
		}
	}
	t.Errorf("no issue %q in\n%s", want, strings.Join(got, "\n"))
}

func TestCleanSurvey(t *testing.T) {
	got := check(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\nc a 14.1421356 225 0\nwalls b 1 1 1 1\n", lint.Options{})
	if len(got) != 0 {
		t.Errorf("issues\n%s", strings.Join(got, "\n"))
	}
}

func TestEveryKindOfIssue(t *testing.T) {
	src := `
fix a 0 0 0
a b 10 0/185 0/0
b c 60 90 0
c d 10 0 0
d c 10 180 0
fix lonely 1 1 1
equate nobody somebody
p q 5 0 0
walls zz 1 1 1 1
extend left yy
flags splay
c - 80 0 0
`
	got := check(t, src, lint.Options{})
	has(t, got, "t.svy:3:1: a to b: the back readings disagree, compass +5.0 clino +0.0")
	has(t, got, "t.svy:4:1: b to c is 60.0 m, longer than 50 m")
	has(t, got, "t.svy:6:1: d to c was read before at 5:1")
	has(t, got, "t.svy:7:1: lonely is fixed but no leg reaches it")
	has(t, got, "t.svy:8:1: nobody is equated but no leg reaches it")
	has(t, got, "t.svy:8:1: somebody is equated but no leg reaches it")
	has(t, got, "t.svy:9:1: nothing ties the piece of cave holding p")
	has(t, got, "t.svy:10:1: walls for zz")
	has(t, got, "t.svy:11:1: extend for yy")
	for _, g := range got {
		if strings.Contains(g, "80.0 m") {
			t.Errorf("a long splay was queried: %s", g)
		}
	}
	// in file order
	for i := 1; i < len(got); i++ {
		if got[i] < got[i-1] && len(got[i]) == len(got[i-1]) {
			t.Errorf("out of order: %s before %s", got[i-1], got[i])
		}
	}
}

func TestLoopsAndBlunders(t *testing.T) {
	src := `
fix a 0 0 0
a p 10 0 0
p b 11.1803399 90 26.5650512
a q 10 90 0
q b 11.1803399 180 26.5650512
a r 7.0710678 45 0
r b 8.6602540 45 35.2643897
`
	got := check(t, src, lint.Options{})
	has(t, got, "t.svy:6:1: q to b is on a traverse that disagrees with the rest by 20.00 m, perhaps compass read from the wrong end")
	has(t, got, "misses by")
	// a looser score still queries the bad traverse, a higher one does not
	if got := check(t, src, lint.Options{BlunderScore: 1000, LoopLimit: 1000}); len(got) != 0 {
		t.Errorf("issues\n%s", strings.Join(got, "\n"))
	}
	// wrong in both tape and compass, which no single mistake explains
	got = check(t, strings.Replace(src, "11.1803399 180 26.5650512", "14 40 26.5650512", 1), lint.Options{})
	has(t, got, "no single reading explains it")
}

func TestLongLegOption(t *testing.T) {
	if got := check(t, "a b 30 0 0\n", lint.Options{LongLeg: 20}); len(got) != 1 {
		t.Errorf("issues %v", got)
	}
}

func TestNothingFixedIsNotQueried(t *testing.T) {
	if got := check(t, "a b 10 0 0\np q 1 0 0\n", lint.Options{}); len(got) != 0 {
		t.Errorf("issues %v", got)
	}
}
