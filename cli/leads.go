package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/stats"
)

func leadsTool(fs *flag.FlagSet) func(*env) error {
	kind := fs.String("kind", "", "list only this kind: lead, dig, aven, sump or choke")
	return func(e *env) error {
		root, n, err := e.loadBoth()
		if err != nil {
			return err
		}
		res, err := adjust.Adjust(n)
		if err != nil {
			return err
		}
		leads, lost := stats.Leads(root, n, res.At)
		for _, m := range lost {
			fmt.Fprintf(e.stderr, "warning: %v: mark for %s, which no leg reaches\n", m.Pos, m.Station)
		}
		rows := [][]string{{"kind", "station", "depth", "east", "north", "note", "marked at"}}
		for _, l := range leads {
			if *kind != "" && l.Mark.Kind != *kind {
				continue
			}
			depth := "-"
			if l.HasDepth {
				depth = fixed(l.Depth, 1) + " m"
			}
			rows = append(rows, []string{l.Mark.Kind, n.Stations[l.Station].Name, depth, fixed(l.At.E, 1), fixed(l.At.N, 1), l.Mark.Note, l.Mark.Pos.String()})
		}
		if len(rows) == 1 {
			fmt.Fprintln(e.stdout, "no open leads")
			return nil
		}
		table(e.stdout, rows, 2, 3, 4)
		fmt.Fprintf(e.stdout, "\n%s\n", plural(len(rows)-1, "open lead", "open leads"))
		return nil
	}
}
