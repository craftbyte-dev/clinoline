package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/stats"
)

func statsTool(fs *flag.FlagSet) func(*env) error {
	units := fs.String("units", "metres", "report lengths in `metres or feet`")
	asJSON := fs.Bool("json", false, "write the figures as JSON, always in metres")
	return func(e *env) error {
		u, err := measure.ParseLengthUnit(*units)
		if err != nil {
			return usageError{err.Error()}
		}
		n, err := e.load()
		if err != nil {
			return err
		}
		res, err := adjust.Adjust(n)
		if err != nil {
			return err
		}
		s := stats.Summarise(n, res.At)
		if *asJSON {
			return e.writeJSON(statsJSON(n, s))
		}
		sym := "m"
		if u == measure.Feet {
			sym = "ft"
		} else if u == measure.Yards {
			sym = "yd"
		}
		length := func(m float64) string { return fixed(u.From(m), 1) + " " + sym }
		name := func(i int) string { return n.Stations[i].Name }

		rows := [][]string{
			{"surveyed length", length(s.Length) + ", " + length(s.Horizontal) + " in plan"},
			{"legs", fmt.Sprintf("%d, and %s of splays", s.Legs, plural(s.Splays, "leg", "legs")) + " (" + length(s.Splay) + ")"},
		}
		if s.Duplicate > 0 {
			rows = append(rows, []string{"duplicate", length(s.Duplicate) + " left out"})
		}
		if s.Surface > 0 {
			rows = append(rows, []string{"surface", length(s.Surface) + " left out"})
		}
		rows = append(rows,
			[]string{"stations", fmt.Sprintf("%d, %d fixed", s.Stations, s.Fixes)},
			[]string{"loops", fmt.Sprint(s.Loops)},
		)
		if s.Stations > 0 {
			top, bottom := res.At[s.Highest], res.At[s.Lowest]
			rows = append(rows,
				[]string{"depth", fmt.Sprintf("%s, from %s at %s to %s at %s", length(s.Depth), name(s.Highest), length(top.Z), name(s.Lowest), length(bottom.Z))},
				[]string{"extent", fmt.Sprintf("%s, between %s and %s", length(s.Extent), name(s.ExtentFrom), name(s.ExtentTo))},
				[]string{"plan box", fmt.Sprintf("%s east by %s north", length(s.Max.E-s.Min.E), length(s.Max.N-s.Min.N))},
			)
		}
		if s.Longest >= 0 {
			l := n.Legs[s.Longest]
			rows = append(rows, []string{"longest leg", fmt.Sprintf("%s, %s to %s", length(l.Vector.Len()), name(l.From), name(l.To))})
		}
		table(e.stdout, rows)
		return nil
	}
}
