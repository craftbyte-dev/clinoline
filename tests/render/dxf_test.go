package render_test

import (
	"encoding/csv"
	"io"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/render"
)

// groups splits a DXF into its code and value pairs.
func groups(t *testing.T, doc string) [][2]string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(doc, "\n"), "\n")
	if len(lines)%2 != 0 {
		t.Fatalf("odd number of lines: %d", len(lines))
	}
	var out [][2]string
	for i := 0; i < len(lines); i += 2 {
		out = append(out, [2]string{lines[i], lines[i+1]})
	}
	return out
}

func TestDXF(t *testing.T) {
	c := load(t, cave)
	var b strings.Builder
	if err := render.DXF(&b, c.n, c.at, true, false); err != nil {
		t.Fatal(err)
	}
	g := groups(t, b.String())
	if g[0] != [2]string{"0", "SECTION"} || g[len(g)-1] != [2]string{"0", "EOF"} {
		t.Errorf("framing %v ... %v", g[0], g[len(g)-1])
	}
	count := map[string]int{}
	layers := map[string]int{}
	for i, p := range g {
		if p[0] == "0" {
			count[p[1]]++
			if (p[1] == "LINE" || p[1] == "TEXT") && g[i+1][0] == "8" {
				layers[g[i+1][1]]++
			}
		}
	}
	if count["LINE"] != 4 || count["TEXT"] != 4 || count["LAYER"] != 5 {
		t.Errorf("entities %v", count)
	}
	if layers[render.LayerLegs] != 2 || layers[render.LayerSurface] != 1 || layers[render.LayerDuplicate] != 1 || layers[render.LayerNames] != 4 {
		t.Errorf("layers %v", layers)
	}
	if !strings.Contains(b.String(), "10\n0.000\n20\n10.000\n30\n0.000\n") {
		t.Errorf("b is not at 0 10 0\n%s", b.String())
	}
}

func TestDXFWithSplaysWithoutNames(t *testing.T) {
	c := load(t, cave)
	var b strings.Builder
	if err := render.DXF(&b, c.n, c.at, false, true); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	if strings.Count(doc, "0\nLINE\n") != 5 || strings.Contains(doc, "TEXT") || !strings.Contains(doc, "8\nSPLAYS\n") {
		t.Errorf("dxf\n%s", doc)
	}
	if err := render.DXF(failing{}, c.n, c.at, true, true); err != io.ErrClosedPipe {
		t.Errorf("write error %v", err)
	}
}

func TestCSV(t *testing.T) {
	c := load(t, "fix a 1 2 3\na b 10 90 0\nb - 1 0 0\nequate b \"c\" d\n")
	var b strings.Builder
	if err := render.CSV(&b, c.n, c.at, false); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(b.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"station", "east", "north", "height", "fixed", "also"},
		{"a", "1.000", "2.000", "3.000", "yes", ""},
		{"b", "11.000", "2.000", "3.000", "no", "c d"},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows %v", rows)
	}
	for i := range want {
		if strings.Join(rows[i], "|") != strings.Join(want[i], "|") {
			t.Errorf("row %d is %v, want %v", i, rows[i], want[i])
		}
	}
	b.Reset()
	if err := render.CSV(&b, c.n, c.at, true); err != nil || !strings.Contains(b.String(), "~1,") {
		t.Errorf("splays %v\n%s", err, b.String())
	}
	if err := render.CSV(failing{}, c.n, c.at, false); err == nil {
		t.Error("no write error")
	}
}
