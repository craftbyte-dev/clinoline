package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/svy"
)

func stationTool(fs *flag.FlagSet) func(*env) error {
	return func(e *env) error {
		if len(e.args) != 2 {
			return usageError{"expected a survey file and a station name"}
		}
		name := e.args[1]
		root, n, err := e.loadNamed(e.args[0])
		if err != nil {
			return err
		}
		i, ok := n.Lookup(name)
		if !ok {
			return fmt.Errorf("there is no station %s; names are written in full, as %s", name, example(n))
		}
		res, err := adjust.Adjust(n)
		if err != nil {
			return err
		}
		walk := n.Propagate()
		s := n.Stations[i]
		rows := [][]string{{"station", s.Name}}
		if len(s.Aliases) > 0 {
			rows = append(rows, []string{"also", strings.Join(s.Aliases, " ")})
		}
		rows = append(rows, []string{"at", strings.Join(coords(res.At[i]), "  ")})
		if s.Fixed {
			rows = append(rows, []string{"fixed", strings.Join(coords(s.Fix), "  ")})
		} else {
			rows = append(rows, []string{"moved", fixed(res.At[i].Sub(walk.At[i]).Len(), 3) + " m by closing the loops"})
		}
		walls, _ := passage.Collect(root, n)
		if w, ok := walls[i]; ok {
			side := func(k int, v float64) string {
				if !w.Has[k] {
					return "-"
				}
				return fixed(v, 2)
			}
			rows = append(rows, []string{"walls", fmt.Sprintf("left %s right %s up %s down %s", side(0, w.Left), side(1, w.Right), side(2, w.Up), side(3, w.Down))})
		}
		root.Walk(func(sv *svy.Survey) {
			for _, m := range sv.Marks {
				if j, ok := n.Lookup(m.Station); ok && j == i {
					rows = append(rows, []string{"mark", strings.TrimSpace(m.Kind + " " + m.Note)})
				}
			}
		})
		table(e.stdout, rows)

		legs := [][]string{{"leg", "length", "bearing", "clino", "line"}}
		for _, li := range n.Adjacent()[i] {
			l := n.Legs[li]
			v, other := l.Vector, l.To
			if l.To == i && l.From != i {
				v, other = v.Neg(), l.From
			}
			kind := ""
			if f := l.Flags(); f != 0 {
				kind = " (" + f.String() + ")"
			}
			legs = append(legs, []string{"to " + n.Stations[other].Name + kind, fixed(v.Len(), 2), fixed(v.Bearing(), 1), signed(v.Inclination(), 1), l.Source.Pos.String()})
		}
		if len(legs) > 1 {
			fmt.Fprintln(e.stdout)
			table(e.stdout, legs, 1, 2, 3)
		}
		return nil
	}
}

// example names a station of the network, to show how names are written.
func example(n *network.Network) string {
	for _, s := range n.Stations {
		if !svy.Anonymous(s.Name) && strings.Contains(s.Name, ".") {
			return s.Name
		}
	}
	if len(n.Stations) > 0 {
		return n.Stations[0].Name
	}
	return "survey.station"
}
