package render

import (
	"fmt"
	"io"
	"math"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Options controls what a drawing shows.
type Options struct {
	// Width is the page width in pixels. Zero means 800, and anything
	// under 200 is taken as 200 so the margins leave room to draw.
	Width float64
	Title string
	// Names labels the stations, Splays draws the splay legs, and Walls
	// fills the passage outlines.
	Names, Splays, Walls bool
	// Depth colours each leg of a plan by its height, with a key.
	Depth bool
}

func (o Options) width() float64 {
	if o.Width <= 0 {
		return 800
	}
	return max(o.Width, 200)
}

const margin = 40

// Plan draws the survey seen from above with north up.
func Plan(w io.Writer, n *network.Network, at []geom.Vec3, outlines []passage.Outline, opt Options) error {
	var xs, ys []float64
	for i, s := range n.Stations {
		if svy.Anonymous(s.Name) && !opt.Splays {
			continue
		}
		x, y := planXY(at[i])
		xs, ys = append(xs, x), append(ys, y)
	}
	if opt.Walls {
		for _, o := range outlines {
			for _, p := range o.Polygon() {
				x, y := planXY(p)
				xs, ys = append(xs, x), append(ys, y)
			}
		}
	}
	v := fit(xs, ys, opt.width(), margin)
	s := &svg{w: w}
	s.open(v.width, v.height, opt.Title)
	s.style()
	if opt.Walls {
		for _, o := range outlines {
			var pts [][2]float64
			for _, p := range o.Polygon() {
				pts = append(pts, [2]float64{v.x(p.E), v.y(p.N)})
			}
			s.polygon(pts, "wall")
		}
	}
	low, high := heightRange(n, at)
	for _, l := range n.Legs {
		f := l.Flags()
		if f&svy.Splay != 0 && !opt.Splays {
			continue
		}
		a, b := at[l.From], at[l.To]
		class := legClass(f&svy.Splay != 0, f&svy.Surface != 0, f&svy.Duplicate != 0)
		if opt.Depth && class == "leg" {
			s.coloured(v.x(a.E), v.y(a.N), v.x(b.E), v.y(b.N), shade((a.Z+b.Z)/2, low, high))
			continue
		}
		s.line(v.x(a.E), v.y(a.N), v.x(b.E), v.y(b.N), class)
	}
	if opt.Names {
		for i, st := range n.Stations {
			if svy.Anonymous(st.Name) {
				continue
			}
			s.text(v.x(at[i].E)+3, v.y(at[i].N)-3, "name", st.Name)
		}
	}
	if opt.Depth {
		key(s, v, low, high)
	}
	decorate(s, v, "N")
	s.close()
	return s.err
}

// decorate adds the scale bar along the bottom and, when an arrow label
// is given, a north arrow in the top right corner.
func decorate(s *svg, v view, arrow string) {
	span := (v.width - 2*v.margin) / v.scale
	bar := niceLength(span)
	y := v.height - v.margin/2
	s.line(v.margin, y, v.margin+bar*v.scale, y, "bar")
	s.text(v.margin, y-5, "note", num(bar)+" m")
	if arrow != "" {
		x := v.width - v.margin/2
		s.line(x, v.margin, x, v.margin/4, "bar")
		s.text(x-3, v.margin+12, "note", arrow)
	}
}

// heightRange is the lowest and highest station that is not a splay end.
func heightRange(n *network.Network, at []geom.Vec3) (float64, float64) {
	low, high := math.Inf(1), math.Inf(-1)
	for i, st := range n.Stations {
		if svy.Anonymous(st.Name) {
			continue
		}
		low, high = math.Min(low, at[i].Z), math.Max(high, at[i].Z)
	}
	if low > high {
		return 0, 0
	}
	return low, high
}

// shade runs from blue at the top of the cave through green to red at the
// bottom, so the deep parts stand out.
func shade(z, low, high float64) string {
	f := 0.0
	if high > low {
		f = (high - z) / (high - low)
	}
	f = math.Max(0, math.Min(1, f))
	// hue from 220 (blue) down to 0 (red)
	return fmt.Sprintf("hsl(%d,75%%,42%%)", int(math.Round(220*(1-f))))
}

// key draws a strip of the colours down the left with the heights at its
// ends.
func key(s *svg, v view, low, high float64) {
	const steps = 10
	x, top, h := v.margin/4, v.margin, (v.height-2*v.margin)/steps
	for i := range steps {
		z := high - (high-low)*float64(i)/(steps-1)
		s.printf(`<rect x="%s" y="%s" width="8" height="%s" fill="%s"/>`+"\n", num(x), num(top+float64(i)*h), num(h), shade(z, low, high))
	}
	s.text(x+10, top+8, "note", fmt.Sprintf("%.0f m", high))
	s.text(x+10, top+steps*h, "note", fmt.Sprintf("%.0f m", low))
}
