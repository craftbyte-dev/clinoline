package render

import (
	"io"

	"github.com/craftbyte-dev/clinoline/extend"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Elevation draws an extended elevation: distance along the sheet across,
// height up. With Walls set, the roof and floor are filled in from the up
// and down measurements along each traverse.
func Elevation(w io.Writer, n *network.Network, e extend.Elevation, walls map[int]svy.Walls, opt Options) error {
	var xs, ys []float64
	for i, s := range n.Stations {
		if svy.Anonymous(s.Name) && !opt.Splays {
			continue
		}
		xs, ys = append(xs, e.X[i]), append(ys, e.Z[i])
		if wl, ok := walls[i]; ok && opt.Walls {
			xs, ys = append(xs, e.X[i], e.X[i]), append(ys, e.Z[i]+wl.Up, e.Z[i]-wl.Down)
		}
	}
	v := fit(xs, ys, opt.width(), margin)
	s := &svg{w: w}
	s.open(v.width, v.height, opt.Title)
	s.style()
	if opt.Walls {
		for _, t := range n.Traverses() {
			st := n.TraverseStations(t)
			var roof, floor [][2]float64
			for _, i := range st {
				wl := walls[i]
				roof = append(roof, [2]float64{v.x(e.X[i]), v.y(e.Z[i] + wl.Up)})
				floor = append(floor, [2]float64{v.x(e.X[i]), v.y(e.Z[i] - wl.Down)})
			}
			for i := len(floor) - 1; i >= 0; i-- {
				roof = append(roof, floor[i])
			}
			s.polygon(roof, "wall")
		}
	}
	for _, l := range n.Legs {
		f := l.Flags()
		if f&svy.Splay != 0 && !opt.Splays {
			continue
		}
		s.line(v.x(e.X[l.From]), v.y(e.Z[l.From]), v.x(e.X[l.To]), v.y(e.Z[l.To]),
			legClass(f&svy.Splay != 0, f&svy.Surface != 0, f&svy.Duplicate != 0))
	}
	if opt.Names {
		for i, st := range n.Stations {
			if !svy.Anonymous(st.Name) {
				s.text(v.x(e.X[i])+3, v.y(e.Z[i])-3, "name", st.Name)
			}
		}
	}
	decorate(s, v, "")
	s.close()
	return s.err
}
