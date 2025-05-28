package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/svy"
)

func reduceTool(fs *flag.FlagSet) func(*env) error {
	splays := fs.Bool("splays", false, "include the far ends of splay legs")
	raw := fs.Bool("raw", false, "walk out from the fixes without closing the loops")
	moved := fs.Bool("moved", false, "add a column showing how far closing the loops moved each station")
	asJSON := fs.Bool("json", false, "write the stations as JSON")
	return func(e *env) error {
		if *raw && *moved {
			return usageError{"-moved compares against the raw walk, so it cannot be used with -raw"}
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
		rows := [][]string{head}
		for i, s := range n.Stations {
			if svy.Anonymous(s.Name) && !*splays {
				continue
			}
			row := append([]string{s.Name}, coords(at[i])...)
			if *moved {
				row = append(row, fmt.Sprintf("%.3f", at[i].Sub(walk.At[i]).Len()))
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
