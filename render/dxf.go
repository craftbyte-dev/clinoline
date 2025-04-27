package render

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Layer names in the DXF file, one for each kind of leg and one for the
// station names, so a CAD user can switch them on and off.
const (
	LayerLegs      = "CENTRELINE"
	LayerSplays    = "SPLAYS"
	LayerSurface   = "SURFACE"
	LayerDuplicate = "DUPLICATE"
	LayerNames     = "STATIONS"
)

type dxf struct {
	w   io.Writer
	err error
}

// pair writes one group code and its value, each on its own line, which
// is all a DXF file is.
func (d *dxf) pair(code int, value string) {
	if d.err != nil {
		return
	}
	_, d.err = io.WriteString(d.w, strconv.Itoa(code)+"\n"+value+"\n")
}

func (d *dxf) num(code int, v float64) { d.pair(code, strconv.FormatFloat(v, 'f', 3, 64)) }

func (d *dxf) point(base int, p geom.Vec3) {
	d.num(base, p.E)
	d.num(base+10, p.N)
	d.num(base+20, p.Z)
}

// DXF writes the centre line in three dimensions as an AutoCAD R12 DXF,
// which every CAD and GIS program reads. Coordinates are in metres.
func DXF(w io.Writer, n *network.Network, at []geom.Vec3, names, splays bool) error {
	d := &dxf{w: w}
	d.pair(0, "SECTION")
	d.pair(2, "TABLES")
	d.pair(0, "TABLE")
	d.pair(2, "LAYER")
	layers := []struct {
		name  string
		color int
	}{{LayerLegs, 7}, {LayerSplays, 8}, {LayerSurface, 3}, {LayerDuplicate, 5}, {LayerNames, 2}}
	d.pair(70, strconv.Itoa(len(layers)))
	for _, l := range layers {
		d.pair(0, "LAYER")
		d.pair(2, l.name)
		d.pair(70, "0")
		d.pair(62, strconv.Itoa(l.color))
		d.pair(6, "CONTINUOUS")
	}
	d.pair(0, "ENDTAB")
	d.pair(0, "ENDSEC")

	d.pair(0, "SECTION")
	d.pair(2, "ENTITIES")
	for _, l := range n.Legs {
		f := l.Flags()
		layer := LayerLegs
		switch {
		case f&svy.Splay != 0:
			if !splays {
				continue
			}
			layer = LayerSplays
		case f&svy.Surface != 0:
			layer = LayerSurface
		case f&svy.Duplicate != 0:
			layer = LayerDuplicate
		}
		d.pair(0, "LINE")
		d.pair(8, layer)
		d.point(10, at[l.From])
		d.point(11, at[l.To])
	}
	if names {
		for i, s := range n.Stations {
			if svy.Anonymous(s.Name) {
				continue
			}
			d.pair(0, "TEXT")
			d.pair(8, LayerNames)
			d.point(10, at[i])
			d.num(40, 0.3)
			d.pair(1, s.Name)
		}
	}
	d.pair(0, "ENDSEC")
	d.pair(0, "EOF")
	return d.err
}

// CSV writes one row per station: its name, position, whether it is
// fixed, and any other names equated to it.
func CSV(w io.Writer, n *network.Network, at []geom.Vec3, splays bool) error {
	rows := [][]string{{"station", "east", "north", "height", "fixed", "also"}}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }
	for i, s := range n.Stations {
		if svy.Anonymous(s.Name) && !splays {
			continue
		}
		fixed := "no"
		if s.Fixed {
			fixed = "yes"
		}
		rows = append(rows, []string{s.Name, f(at[i].E), f(at[i].N), f(at[i].Z), fixed, strings.Join(s.Aliases, " ")})
	}
	return csv.NewWriter(w).WriteAll(rows)
}
