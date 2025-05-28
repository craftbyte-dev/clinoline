package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/clinoline/blunder"
	"github.com/craftbyte-dev/clinoline/network"
)

func blundersTool(fs *flag.FlagSet) func(*env) error {
	over := fs.Float64("over", 3, "show traverses scoring more than this; about 1 is normal")
	all := fs.Bool("all", false, "show every traverse on a loop, whatever its score")
	return func(e *env) error {
		if *over < 0 {
			return usageError{"the score to show cannot be negative"}
		}
		n, err := e.load()
		if err != nil {
			return err
		}
		suspects, err := blunder.Find(n)
		if err != nil {
			return err
		}
		if len(suspects) == 0 {
			fmt.Fprintln(e.stdout, "no loops, so no leg can be checked against another")
			return nil
		}
		rows := [][]string{{"score", "gap", "traverse", "likely"}}
		for _, s := range suspects {
			if !*all && s.Score <= *over {
				continue
			}
			rows = append(rows, []string{
				fmt.Sprintf("%.1f", s.Score),
				fmt.Sprintf("%.2f m", s.Gap.Len()),
				describeTraverse(n, s.Traverse),
				likely(n, s),
			})
		}
		if len(rows) == 1 {
			fmt.Fprintf(e.stdout, "no traverse scores over %g: the loops agree with each other\n", *over)
			return nil
		}
		table(e.stdout, rows, 0, 1)
		return nil
	}
}

// describeTraverse names a traverse by its ends, and by its one middle
// station too when it has only two legs, since parallel routes between
// the same two junctions are otherwise told apart only by their lengths.
func describeTraverse(n *network.Network, t network.Traverse) string {
	st := n.TraverseStations(t)
	first, last := n.Stations[st[0]].Name, n.Stations[st[len(st)-1]].Name
	switch len(t.Steps) {
	case 1:
		return first + " to " + last
	case 2:
		return fmt.Sprintf("%s to %s by %s", first, last, n.Stations[st[1]].Name)
	}
	return fmt.Sprintf("%s to %s, %d legs", first, last, len(t.Steps))
}

// likely names the best guess, with the line of the file it points to.
func likely(n *network.Network, s blunder.Suspect) string {
	g := s.Guesses[0]
	if g.Kind == blunder.Unexplained {
		return "no single reading explains it"
	}
	l := n.Legs[g.Leg]
	src := l.Source
	what := g.Kind.String()
	switch g.Kind {
	case blunder.TapeMisread:
		what = "tape out by " + signed(g.By, 2) + " m"
	case blunder.CompassMisread:
		what = "compass out by " + signed(g.By, 1) + " degrees"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s to %s, %s", src.Pos, src.From, src.To, what)
	if g.Left > 0.005 {
		fmt.Fprintf(&b, ", still %.2f m out", g.Left)
	}
	return b.String()
}
