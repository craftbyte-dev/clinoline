package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/calib"
	"github.com/craftbyte-dev/clinoline/measure"
)

func calibTool(fs *flag.FlagSet) func(*env) error {
	legs := fs.Bool("legs", false, "list each course leg with how far each instrument was out on it")
	return func(e *env) error {
		root, _, err := e.loadBoth()
		if err != nil {
			return err
		}
		course, err := calib.Collect(root)
		if err != nil {
			return err
		}
		r, err := calib.Analyse(course)
		if err != nil {
			return err
		}
		if *legs {
			rows := [][]string{{"leg", "tape", "true", "compass", "clino"}}
			for _, l := range course {
				t := l.True
				rows = append(rows, []string{
					l.Source.From + " " + l.Source.To,
					fixed(l.Read.Tape, 3), fixed(t.Len(), 3),
					signed(measure.Difference(t.Bearing(), l.Read.Compass+l.Declination), 2),
					signed(l.Read.Clino.Degrees-t.Inclination(), 2),
				})
			}
			table(e.stdout, rows, 1, 2, 3, 4)
			fmt.Fprintln(e.stdout)
		}
		rows := [][]string{{"instrument", "legs", "zero", "scatter"}}
		add := func(name string, a calib.Angle) {
			if a.N > 0 {
				rows = append(rows, []string{name, fmt.Sprint(a.N), signed(a.Zero, 2) + " deg", fmt.Sprintf("%.2f deg", a.SD)})
			}
		}
		add("compass", r.Compass)
		add("clino", r.Clino)
		add("back compass", r.BackCompass)
		add("back clino", r.BackClino)
		rows = append(rows, []string{"tape", fmt.Sprint(r.Tape.N), signed(r.Tape.Zero, 3) + " m", fmt.Sprintf("%.3f m, scale %.4f", r.Tape.SD, r.Tape.Scale)})
		table(e.stdout, rows, 1)
		if lines := r.Lines(); lines != "" {
			fmt.Fprintf(e.stdout, "\nto correct readings taken with these instruments:\n\n%s", lines)
		} else {
			fmt.Fprintln(e.stdout, "\nthe instruments read true within what the course can tell")
		}
		return nil
	}
}
