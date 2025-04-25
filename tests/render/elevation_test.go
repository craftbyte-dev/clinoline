package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/extend"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/render"
)

func TestElevation(t *testing.T) {
	c := load(t, cave)
	dirs, _ := extend.Collect(c.root, c.n)
	el := extend.Lay(c.n, c.at, dirs)
	walls, _ := passage.Collect(c.root, c.n)
	var b strings.Builder
	if err := render.Elevation(&b, c.n, el, walls, render.Options{Walls: true, Names: true, Splays: true}); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	count := wellFormed(t, doc)
	// five legs and the scale bar, with no north arrow on an elevation
	if count["line"] != 6 || strings.Contains(doc, ">N<") {
		t.Errorf("%d lines\n%s", count["line"], doc)
	}
	if count["polygon"] == 0 || !strings.Contains(doc, ">b</text>") {
		t.Errorf("walls or names missing\n%s", doc)
	}
}

func TestElevationPutsUpAtTheTop(t *testing.T) {
	c := load(t, "fix a 0 0 0\na b 100 - UP\n")
	el := extend.Lay(c.n, c.at, nil)
	var b strings.Builder
	if err := render.Elevation(&b, c.n, el, nil, render.Options{Width: 240}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `<line class="leg" x1="40" y1="200" x2="40" y2="40"/>`) {
		t.Errorf("up is not up\n%s", b.String())
	}
	if strings.Contains(b.String(), "polygon") {
		t.Error("walls drawn when not asked for")
	}
}

func TestElevationReportsWriteErrors(t *testing.T) {
	c := load(t, cave)
	if err := render.Elevation(failing{}, c.n, extend.Lay(c.n, c.at, nil), nil, render.Options{}); err == nil {
		t.Error("no error")
	}
}
