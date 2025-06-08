package cli

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/stats"
)

func diffTool(fs *flag.FlagSet) func(*env) error {
	over := fs.Float64("over", 0.01, "list stations that moved more than this many `metres`")
	quiet := fs.Bool("q", false, "say only whether anything moved, by the exit status")
	return func(e *env) error {
		if len(e.args) != 2 {
			return usageError{"expected the old survey file and the new one"}
		}
		if *over < 0 {
			return usageError{"the distance cannot be negative"}
		}
		_, old, err := e.loadNamed(e.args[0])
		if err != nil {
			return err
		}
		_, cur, err := e.loadNamed(e.args[1])
		if err != nil {
			return err
		}
		a, err := adjust.Adjust(old)
		if err != nil {
			return err
		}
		b, err := adjust.Adjust(cur)
		if err != nil {
			return err
		}
		c := stats.Compare(old, a.At, cur, b.At, *over)
		changed := len(c.Moved)+len(c.Added)+len(c.Removed) > 0
		if *quiet {
			if changed {
				return errors.New("the surveys differ")
			}
			return nil
		}
		if len(c.Moved) > 0 {
			rows := [][]string{{"station", "moved", "east", "north", "up"}}
			for _, m := range c.Moved {
				d := m.By()
				rows = append(rows, []string{m.Name, fixed(d.Len(), 3), signed(d.E, 3), signed(d.N, 3), signed(d.Z, 3)})
			}
			table(e.stdout, rows, 1, 2, 3, 4)
			fmt.Fprintln(e.stdout)
		}
		if len(c.Added) > 0 {
			fmt.Fprintf(e.stdout, "new: %s\n", strings.Join(c.Added, " "))
		}
		if len(c.Removed) > 0 {
			fmt.Fprintf(e.stdout, "gone: %s\n", strings.Join(c.Removed, " "))
		}
		fmt.Fprintf(e.stdout, "%s moved more than %g m, %d within it\n", plural(len(c.Moved), "station", "stations"), *over, c.Same)
		return nil
	}
}
