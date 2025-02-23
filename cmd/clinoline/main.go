// Command clinoline reduces cave survey data: it turns the tape, compass
// and clino readings in a survey book into station positions, closes the
// loops, and draws the result.
package main

import (
	"os"

	"github.com/craftbyte-dev/clinoline/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
