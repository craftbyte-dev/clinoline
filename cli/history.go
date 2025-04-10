package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/clinoline/stats"
)

func historyTool(fs *flag.FlagSet) func(*env) error {
	trips := fs.Bool("trips", false, "list every survey trip as well as the totals")
	return func(e *env) error {
		root, n, err := e.loadBoth()
		if err != nil {
			return err
		}
		h := stats.Record(root, n)
		if len(h.Trips) == 0 {
			fmt.Fprintln(e.stdout, "no legs have been surveyed yet")
			return nil
		}
		if *trips {
			rows := [][]string{{"survey", "date", "legs", "length", "team"}}
			for _, t := range h.Trips {
				var names []string
				for _, m := range t.Team {
					names = append(names, m.Name)
				}
				rows = append(rows, []string{t.Name, t.Date.String(), fmt.Sprint(t.Legs), fixed(t.Length, 1) + " m", strings.Join(names, ", ")})
			}
			table(e.stdout, rows, 2, 3)
			fmt.Fprintln(e.stdout)
		}
		rows := [][]string{{"year", "surveys", "length"}}
		for _, y := range h.ByYear {
			rows = append(rows, []string{y.Key, fmt.Sprint(y.Surveys), fixed(y.Length, 1) + " m"})
		}
		table(e.stdout, rows, 1, 2)
		if len(h.ByPerson) > 0 {
			fmt.Fprintln(e.stdout)
			rows = [][]string{{"surveyor", "surveys", "length"}}
			for _, p := range h.ByPerson {
				rows = append(rows, []string{p.Key, fmt.Sprint(p.Surveys), fixed(p.Length, 1) + " m"})
			}
			table(e.stdout, rows, 1, 2)
		}
		return nil
	}
}
