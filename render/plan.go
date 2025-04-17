package render

import (
	"io"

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
	for _, l := range n.Legs {
		f := l.Flags()
		if f&svy.Splay != 0 && !opt.Splays {
			continue
		}
		a, b := at[l.From], at[l.To]
		s.line(v.x(a.E), v.y(a.N), v.x(b.E), v.y(b.N), legClass(f&svy.Splay != 0, f&svy.Surface != 0, f&svy.Duplicate != 0))
	}
	if opt.Names {
		for i, st := range n.Stations {
			if svy.Anonymous(st.Name) {
				continue
			}
			s.text(v.x(at[i].E)+3, v.y(at[i].N)-3, "name", st.Name)
		}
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
