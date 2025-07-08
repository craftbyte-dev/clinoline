package cli

import (
	"errors"
	"flag"
	"fmt"

	"github.com/craftbyte-dev/clinoline/lint"
)

// jsonIssue is one query in the form editors expect for a problem list.
type jsonIssue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Message string `json:"message"`
}

func checkTool(fs *flag.FlagSet) func(*env) error {
	long := fs.Float64("long", 50, "query legs longer than this many `metres`")
	loops := fs.Float64("loops", 2, "query loops missing by more than this `percent`")
	score := fs.Float64("score", 3, "query traverses with a blunder score over this")
	near := fs.Float64("near", 0.05, "query unjoined stations closer than this many `metres`")
	asJSON := fs.Bool("json", false, "write the queries as JSON, for an editor or another tool")
	return func(e *env) error {
		root, n, err := e.loadBoth()
		if err != nil {
			return err
		}
		issues, err := lint.Check(root, n, lint.Options{LongLeg: *long, LoopLimit: *loops, BlunderScore: *score, Coincident: *near})
		if err != nil {
			return err
		}
		if *asJSON {
			out := []jsonIssue{}
			for _, i := range issues {
				out = append(out, jsonIssue{File: i.Pos.File, Line: i.Pos.Line, Col: i.Pos.Col, Message: i.Msg})
			}
			if err := e.writeJSON(out); err != nil {
				return err
			}
			if len(issues) > 0 {
				return errors.New(plural(len(issues), "thing", "things") + " to look at")
			}
			return nil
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
