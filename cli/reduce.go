package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/svy"
)

func reduceTool(fs *flag.FlagSet) func(*env) error {
	splays := fs.Bool("splays", false, "include the far ends of splay legs")
	return func(e *env) error {
		n, err := e.load()
		if err != nil {
			return err
		}
		p := n.Propagate()
		rows := [][]string{{"station", "east", "north", "height"}}
		for i, s := range n.Stations {
			if svy.Anonymous(s.Name) && !*splays {
				continue
			}
			at := p.At[i]
			rows = append(rows, []string{s.Name, fmt.Sprintf("%.3f", at.E), fmt.Sprintf("%.3f", at.N), fmt.Sprintf("%.3f", at.Z)})
		}
		table(e.stdout, rows, 1, 2, 3)
		for _, i := range p.Floating {
			fmt.Fprintf(e.stderr, "note: nothing is fixed in the piece of cave holding %s, so it starts at the origin\n", n.Stations[i].Name)
		}
		return nil
	}
}
