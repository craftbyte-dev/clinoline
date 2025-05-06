package cli

import (
	"errors"
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/lint"
)

func checkTool(fs *flag.FlagSet) func(*env) error {
	long := fs.Float64("long", 50, "query legs longer than this many `metres`")
	loops := fs.Float64("loops", 2, "query loops missing by more than this `percent`")
	score := fs.Float64("score", 3, "query traverses with a blunder score over this")
	return func(e *env) error {
		root, n, err := e.loadBoth()
		if err != nil {
			return err
		}
		issues, err := lint.Check(root, n, lint.Options{LongLeg: *long, LoopLimit: *loops, BlunderScore: *score})
		if err != nil {
			return err
		}
		for _, i := range issues {
			fmt.Fprintln(e.stdout, i)
		}
		if len(issues) > 0 {
			return errors.New(plural(len(issues), "thing", "things") + " to look at")
		}
		fmt.Fprintln(e.stdout, "nothing to query")
		return nil
	}
}
