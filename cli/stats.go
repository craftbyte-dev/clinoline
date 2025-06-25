package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/stats"
)

func statsTool(fs *flag.FlagSet) func(*env) error {
	units := fs.String("units", "metres", "report lengths in `metres or feet`")
	asJSON := fs.Bool("json", false, "write the figures as JSON, always in metres")
	by := fs.String("by", "", "break the length down by `survey` instead")
	return func(e *env) error {
		u, err := measure.ParseLengthUnit(*units)
		if err != nil {
			return usageError{err.Error()}
		}
		root, n, err := e.loadBoth()
		if err != nil {
			return err
		}
		if *by != "" && *by != "survey" {
			return usageError{"stats can only be broken down by survey"}
		}
		walls, _ := passage.Collect(root, n)
		vol := stats.Estimate(n, walls)
		res, err := adjust.Adjust(n)
		if err != nil {
			return err
		}
		if *by == "survey" {
			sym := map[measure.LengthUnit]string{measure.Metres: "m", measure.Feet: "ft", measure.Yards: "yd"}[u]
			rows := [][]string{{"survey", "legs", "length", "top", "bottom"}}
			// every leg starts at a named station, so every part has a
			// top and a bottom
			for _, p := range stats.Parts(root, n, res.At) {
				rows = append(rows, []string{p.Name, fmt.Sprint(p.Legs), fixed(u.From(p.Length), 1) + " " + sym, fixed(u.From(p.Top), 1), fixed(u.From(p.Bottom), 1)})
			}
			table(e.stdout, rows, 1, 2, 3, 4)
			return nil
		}
		s := stats.Summarise(n, res.At)
		if *asJSON {
			j := statsJSON(n, s)
			j.Volume, j.VolumeLegs = mm(vol.Total), vol.Legs
			return e.writeJSON(j)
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
		if vol.Legs > 0 {
			cubic := "m3"
			total := vol.Total
			if u != measure.Metres {
				total, cubic = u.From(u.From(u.From(vol.Total))), sym+"3"
			}
			b := n.Legs[vol.Biggest]
			rows = append(rows, []string{"volume", fmt.Sprintf("about %s %s from %d legs (%s) with walls at both ends; most at %s to %s",
				fixed(total, 0), cubic, vol.Legs, length(vol.Length), name(b.From), name(b.To))})
		}
		if s.Longest >= 0 {
			l := n.Legs[s.Longest]
			rows = append(rows, []string{"longest leg", fmt.Sprintf("%s, %s to %s", length(l.Vector.Len()), name(l.From), name(l.To))})
		}
		table(e.stdout, rows)
		return nil
	}
}
