package render_test

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/render"
	"github.com/craftbyte-dev/clinoline/svy"
)

type loaded struct {
	root  *svy.Survey
	n     *network.Network
	at    []geom.Vec3
	walls []passage.Outline
}

func load(t *testing.T, src string) loaded {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := adjust.Adjust(n)
	if err != nil {
		t.Fatal(err)
	}
	w, _ := passage.Collect(root, n)
	return loaded{root, n, r.At, passage.Outlines(n, r.At, w)}
}

// wellFormed parses the drawing as XML and counts its elements by name.
func wellFormed(t *testing.T, doc string) map[string]int {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(doc))
	count := map[string]int{}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not well formed: %v\n%s", err, doc)
		}
		if se, ok := tok.(xml.StartElement); ok {
			count[se.Name.Local]++
		}
	}
	return count
}

const cave = `
fix a 0 0 0
a b 10 0 0
b c 10 90 -10
b - 2 270 0
flags surface
a z 5 180 0
flags duplicate
b c 10 90 -10
walls a 1 1 1 1
walls b 1 2 1 1
walls c 1 1 - 1
`

func TestPlanDrawsLegsByKind(t *testing.T) {
	c := load(t, cave)
	var b strings.Builder
	if err := render.Plan(&b, c.n, c.at, c.walls, render.Options{Title: "Ogof <Test> & Co"}); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	count := wellFormed(t, doc)
	// four legs, the bar and the arrow
	if count["line"] != 6 {
		t.Errorf("%d lines\n%s", count["line"], doc)
	}
	for _, class := range []string{`class="leg"`, `class="surface"`, `class="duplicate"`} {
		if !strings.Contains(doc, class) {
			t.Errorf("no %s", class)
		}
	}
	if strings.Contains(doc, `class="splay"`) || strings.Contains(doc, `class="wall"`) || strings.Contains(doc, `class="name"`) {
		t.Errorf("drew what was not asked for\n%s", doc)
	}
	if !strings.Contains(doc, "<title>Ogof &lt;Test&gt; &amp; Co</title>") {
		t.Errorf("title not escaped")
	}
	if !strings.Contains(doc, `width="800"`) {
		t.Errorf("default width missing")
	}
}

func TestPlanWithEverything(t *testing.T) {
	c := load(t, cave)
	var b strings.Builder
	opt := render.Options{Width: 400, Names: true, Splays: true, Walls: true}
	if err := render.Plan(&b, c.n, c.at, c.walls, opt); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	count := wellFormed(t, doc)
	if count["polygon"] != len(c.walls) || count["polygon"] == 0 {
		t.Errorf("%d polygons for %d outlines", count["polygon"], len(c.walls))
	}
	if !strings.Contains(doc, `class="splay"`) || !strings.Contains(doc, `>a</text>`) || strings.Contains(doc, ">~1<") {
		t.Errorf("names or splays wrong\n%s", doc)
	}
	if !strings.Contains(doc, `width="400"`) {
		t.Errorf("width not used")
	}
}

func TestPlanPutsNorthUp(t *testing.T) {
	c := load(t, "fix a 0 0 0\na b 100 0 0\n")
	var b strings.Builder
	if err := render.Plan(&b, c.n, c.at, nil, render.Options{Width: 240}); err != nil {
		t.Fatal(err)
	}
	// a runs from the bottom margin up to the top margin
	if !strings.Contains(b.String(), `<line class="leg" x1="40" y1="200" x2="40" y2="40"/>`) {
		t.Errorf("north is not up\n%s", b.String())
	}
	// 100 m across 160 px puts a 20 m bar at 32 px
	if !strings.Contains(b.String(), `x2="72"`) || !strings.Contains(b.String(), ">20 m<") {
		t.Errorf("scale bar\n%s", b.String())
	}
}

func TestPlanOfNothing(t *testing.T) {
	c := load(t, "")
	var b strings.Builder
	if err := render.Plan(&b, c.n, c.at, nil, render.Options{}); err != nil {
		t.Fatal(err)
	}
	wellFormed(t, b.String())
}

type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestPlanReportsWriteErrors(t *testing.T) {
	c := load(t, cave)
	if err := render.Plan(failing{}, c.n, c.at, nil, render.Options{}); err != io.ErrClosedPipe {
		t.Errorf("got %v", err)
	}
}

func TestPlanOfOneStationAndANarrowPage(t *testing.T) {
	c := load(t, "fix a 5 5 5\n")
	var b strings.Builder
	if err := render.Plan(&b, c.n, c.at, nil, render.Options{Width: 50}); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	wellFormed(t, doc)
	// a lone station is drawn as if the cave were a metre across
	if !strings.Contains(doc, `width="200"`) || !strings.Contains(doc, ">0.2 m<") {
		t.Errorf("one station\n%s", doc)
	}
}

func TestScaleBarLengths(t *testing.T) {
	for _, c := range []struct {
		src  string
		want string
	}{
		{"fix a 0 0 0\na b 30 0 0\n", ">10 m<"},
		{"fix a 0 0 0\na b 70 0 0\n", ">20 m<"},
		{"fix a 0 0 0\na b 900 0 0\n", ">200 m<"},
	} {
		x := load(t, c.src)
		var b strings.Builder
		if err := render.Plan(&b, x.n, x.at, nil, render.Options{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.String(), c.want) {
			t.Errorf("%q has no %s bar", c.src, c.want)
		}
	}
}

func TestPlanColouredByDepth(t *testing.T) {
	c := load(t, "fix a 0 0 100\na b 10 0 0\nb c 50 - DOWN\nc d 10 90 0\nflags surface\na z 5 270 0\n")
	var b strings.Builder
	if err := render.Plan(&b, c.n, c.at, nil, render.Options{Depth: true}); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	count := wellFormed(t, doc)
	// the top leg is blue, the bottom one red, the shaft half way
	for _, w := range []string{"stroke:hsl(220,75%,42%)", "stroke:hsl(0,75%,42%)", "stroke:hsl(110,75%,42%)"} {
		if !strings.Contains(doc, w) {
			t.Errorf("no %s\n%s", w, doc)
		}
	}
	if count["rect"] != 11 || !strings.Contains(doc, ">100 m<") || !strings.Contains(doc, ">50 m<") {
		t.Errorf("key missing\n%s", doc)
	}
	if !strings.Contains(doc, `class="surface"`) {
		t.Error("the surface leg lost its own style")
	}
}

func TestPlanDepthOfALevelCave(t *testing.T) {
	c := load(t, "fix a 0 0 0\na b 10 0 0\n")
	var b strings.Builder
	if err := render.Plan(&b, c.n, c.at, nil, render.Options{Depth: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "stroke:hsl(220,75%,42%)") {
		t.Errorf("level cave\n%s", b.String())
	}
	e := load(t, "")
	b.Reset()
	if err := render.Plan(&b, e.n, e.at, nil, render.Options{Depth: true}); err != nil {
		t.Fatal(err)
	}
	wellFormed(t, b.String())
}
