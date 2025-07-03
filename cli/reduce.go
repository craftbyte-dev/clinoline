package cli

import (
	"flag"
	"fmt"
	"sort"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/svy"
)

func reduceTool(fs *flag.FlagSet) func(*env) error {
	splays := fs.Bool("splays", false, "include the far ends of splay legs")
	raw := fs.Bool("raw", false, "walk out from the fixes without closing the loops")
	moved := fs.Bool("moved", false, "add a column showing how far closing the loops moved each station")
	asJSON := fs.Bool("json", false, "write the stations as JSON")
	units := fs.String("units", "metres", "give positions in `metres or feet`")
	order := fs.String("sort", "file", "list the stations in `file`, name, height or moved order")
	return func(e *env) error {
		if *raw && *moved {
			return usageError{"-moved compares against the raw walk, so it cannot be used with -raw"}
		}
		u, err := measure.ParseLengthUnit(*units)
		if err != nil {
			return usageError{err.Error()}
		}
		switch *order {
		case "file", "name", "height":
		case "moved":
			if !*moved {
				return usageError{"-sort moved needs -moved"}
			}
		default:
			return usageError{fmt.Sprintf("cannot sort by %q: use file, name, height or moved", *order)}
		}
		n, err := e.load()
		if err != nil {
			return err
		}
		walk := n.Propagate()
		at, floating := walk.At, walk.Floating
		if !*raw {
			res, err := adjust.Adjust(n)
			if err != nil {
				return err
			}
			at, floating = res.At, res.Floating
		}
		if *asJSON {
			return e.writeJSON(stationsJSON(n, at, *splays))
		}
		head := []string{"station", "east", "north", "height"}
		if *moved {
			head = append(head, "moved")
		}
		var list []int
		for i, s := range n.Stations {
			if !svy.Anonymous(s.Name) || *splays {
				list = append(list, i)
			}
		}
		shift := func(i int) float64 { return at[i].Sub(walk.At[i]).Len() }
		switch *order {
		case "name":
			sort.SliceStable(list, func(a, b int) bool { return n.Stations[list[a]].Name < n.Stations[list[b]].Name })
		case "height":
			sort.SliceStable(list, func(a, b int) bool { return at[list[a]].Z > at[list[b]].Z })
		case "moved":
			sort.SliceStable(list, func(a, b int) bool { return shift(list[a]) > shift(list[b]) })
		}
		rows := [][]string{head}
		for _, i := range list {
			p := at[i]
			row := []string{n.Stations[i].Name, fixed(u.From(p.E), 3), fixed(u.From(p.N), 3), fixed(u.From(p.Z), 3)}
			if *moved {
				row = append(row, fixed(u.From(shift(i)), 3))
			}
			rows = append(rows, row)
		}
		table(e.stdout, rows, 1, 2, 3, 4)
		for _, i := range floating {
			fmt.Fprintf(e.stderr, "note: nothing is fixed in the piece of cave holding %s, so it starts at the origin\n", n.Stations[i].Name)
		}
		return nil
	}
}
