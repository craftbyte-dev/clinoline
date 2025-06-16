// Package render draws a reduced survey: the plan and the extended
// elevation as SVG, and the centre line for CAD as DXF.
package render

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
)

// view maps survey coordinates onto the page. Survey axes run east and
// north; the page runs right and down, so north is flipped.
type view struct {
	minX, maxY float64
	scale      float64 // page units per metre
	margin     float64
	width      float64
	height     float64
}

// fit chooses a view that puts every point inside a page of the given
// width, keeping the aspect, with a margin all round.
func fit(xs, ys []float64, width, margin float64) view {
	v := view{margin: margin, width: width, scale: 1}
	if len(xs) == 0 {
		v.height = 2 * margin
		return v
	}
	minX, maxX := xs[0], xs[0]
	minY, maxY := ys[0], ys[0]
	for i := range xs {
		minX, maxX = math.Min(minX, xs[i]), math.Max(maxX, xs[i])
		minY, maxY = math.Min(minY, ys[i]), math.Max(maxY, ys[i])
	}
	span := math.Max(maxX-minX, maxY-minY)
	if span < 1 {
		span = 1
	}
	v.minX, v.maxY = minX, maxY
	v.scale = (width - 2*margin) / span
	v.height = (maxY-minY)*v.scale + 2*margin
	return v
}

func (v view) x(e float64) float64 { return (e-v.minX)*v.scale + v.margin }
func (v view) y(n float64) float64 { return (v.maxY-n)*v.scale + v.margin }

// num writes a page coordinate to two places without a needless
// fraction. Everything drawn lies inside the margins, so it is never
// negative.
func num(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

// escape makes text safe inside an SVG text element or attribute.
func escape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

type svg struct {
	w   io.Writer
	err error
}

func (s *svg) printf(format string, args ...any) {
	if s.err == nil {
		_, s.err = fmt.Fprintf(s.w, format, args...)
	}
}

func (s *svg) open(width, height float64, title string) {
	s.printf(`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`+"\n",
		num(width), num(height), num(width), num(height))
	s.printf("<title>%s</title>\n", escape(title))
	s.printf(`<rect width="100%%" height="100%%" fill="white"/>` + "\n")
}

func (s *svg) close() { s.printf("</svg>\n") }

func (s *svg) line(x1, y1, x2, y2 float64, class string) {
	s.printf(`<line class="%s" x1="%s" y1="%s" x2="%s" y2="%s"/>`+"\n", class, num(x1), num(y1), num(x2), num(y2))
}

// coloured draws a centre line leg in a colour of its own.
func (s *svg) coloured(x1, y1, x2, y2 float64, colour string) {
	s.printf(`<line class="leg" style="stroke:%s" x1="%s" y1="%s" x2="%s" y2="%s"/>`+"\n", colour, num(x1), num(y1), num(x2), num(y2))
}

func (s *svg) polygon(pts [][2]float64, class string) {
	var b strings.Builder
	for i, p := range pts {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(num(p[0]) + "," + num(p[1]))
	}
	s.printf(`<polygon class="%s" points="%s"/>`+"\n", class, b.String())
}

func (s *svg) text(x, y float64, class, body string) {
	s.printf(`<text class="%s" x="%s" y="%s">%s</text>`+"\n", class, num(x), num(y), escape(body))
}

func (s *svg) style() {
	s.printf("<style>\n" +
		".leg{stroke:#1d3557;stroke-width:1.2;fill:none}\n" +
		".splay{stroke:#a8b3bd;stroke-width:0.5}\n" +
		".surface{stroke:#2a7d4f;stroke-width:1;stroke-dasharray:4 3}\n" +
		".duplicate{stroke:#1d3557;stroke-width:0.8;stroke-dasharray:2 2}\n" +
		".wall{fill:#f1e3c8;stroke:#8c6d3f;stroke-width:0.6}\n" +
		".name{font:9px sans-serif;fill:#333}\n" +
		".note{font:10px sans-serif;fill:#000}\n" +
		".bar{stroke:#000;stroke-width:2}\n" +
		"</style>\n")
}

// niceLength picks a round length for a scale bar about a fifth of the
// drawing wide: 1, 2 or 5 times a power of ten.
func niceLength(span float64) float64 {
	target := span / 5
	p := math.Pow(10, math.Floor(math.Log10(target)))
	for _, m := range []float64{1, 2, 5} {
		if m*p >= target {
			return m * p
		}
	}
	return 10 * p
}

// legClass picks how a leg is drawn from its flags.
func legClass(splay, surface, duplicate bool) string {
	switch {
	case splay:
		return "splay"
	case surface:
		return "surface"
	case duplicate:
		return "duplicate"
	}
	return "leg"
}

// planXY is the plan projection used by the plan drawing.
func planXY(p geom.Vec3) (float64, float64) { return p.E, p.N }
