package cli

import (
	"errors"
	"flag"
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/clinoline/network"
)

func loopsTool(fs *flag.FlagSet) func(*env) error {
	limit := fs.Float64("limit", 0, "fail when any loop misses by more than this `percent` of its length")
	all := fs.Bool("stations", false, "list every station a loop passes through, not just the first few")
	asJSON := fs.Bool("json", false, "write the loops as JSON")
	return func(e *env) error {
		if *limit < 0 {
			return usageError{"the limit cannot be negative"}
		}
		n, err := e.load()
		if err != nil {
			return err
		}
		loops := n.Loops()
		if *asJSON {
			return e.writeJSON(loopsJSON(n, loops))
		}
		if len(loops) == 0 {
			fmt.Fprintln(e.stdout, "no loops: the survey is a tree, so nothing can be checked by closure")
			return nil
		}
		order := make([]int, len(loops))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool { return loops[order[a]].Error() > loops[order[b]].Error() })

		rows := [][]string{{"loop", "legs", "length", "misses", "east", "north", "up", "error", "through"}}
		over := 0
		var sum float64
		for _, i := range order {
			l := loops[i]
			mark := ""
			if *limit > 0 && l.Error() > *limit {
				mark = " *"
				over++
			}
			sum += l.Error()
			m := l.Misclosure
			rows = append(rows, []string{
				fmt.Sprint(i + 1), fmt.Sprint(len(l.Steps)), fmt.Sprintf("%.2f", l.Length), fmt.Sprintf("%.3f", m.Len()),
				fmt.Sprintf("%+.3f", m.E), fmt.Sprintf("%+.3f", m.N), fmt.Sprintf("%+.3f", m.Z),
				fmt.Sprintf("%.2f%%", l.Error()) + mark, through(n, l, *all),
			})
		}
		table(e.stdout, rows, 0, 1, 2, 3, 4, 5, 6)
		worst := loops[order[0]]
		fmt.Fprintf(e.stdout, "\n%d loops, worst %.2f%%, mean %.2f%%\n", len(loops), worst.Error(), sum/float64(len(loops)))
		if over > 0 {
			return errors.New(plural(over, "loop misses", "loops miss") + fmt.Sprintf(" by more than %g%%", *limit))
		}
		return nil
	}
}

// through describes the stations of a loop briefly.
func through(n *network.Network, l network.Loop, all bool) string {
	st := n.LoopStations(l)
	var names []string
	for _, i := range st {
		names = append(names, n.Stations[i].Name)
	}
	prefix := ""
	if l.Closing == -1 {
		prefix = "fixes "
	}
	if !all && len(names) > 6 {
		return prefix + strings.Join(names[:3], " ") + " ... " + strings.Join(names[len(names)-2:], " ")
	}
	return prefix + strings.Join(names, " ")
}

func plural(k int, one, many string) string {
	if k == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", k, many)
}
