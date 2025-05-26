// Package cli is the clinoline command line.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Version is the release the command reports.
const Version = "0.1.0"

// Exit statuses.
const (
	OK = 0
	// Problems means the survey was read but something in it needs
	// looking at: a file that does not parse, say.
	Problems = 1
	// Usage means the command line itself was wrong.
	Usage = 2
)

type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	args           []string
}

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

type tool struct {
	name, args, about string
	flags             func(fs *flag.FlagSet) func(e *env) error
}

var tools []tool

func init() {
	tools = []tool{
		{"check", "[-long metres] [-loops percent] [-score n] <file.svy>", "query anything in the book that looks wrong", checkTool},
		{"reduce", "[-splays] [-raw | -moved] <file.svy>", "close the loops and print the position of every station", reduceTool},
		{"loops", "[-limit percent] [-stations] <file.svy>", "list the loops, worst closure first", loopsTool},
		{"stats", "[-units metres|feet] <file.svy>", "report the surveyed length, depth and extent", statsTool},
		{"blunders", "[-over score] [-all] <file.svy>", "point at the legs most likely to be misread", blundersTool},
		{"history", "[-trips] <file.svy>", "total the length surveyed by year and by surveyor", historyTool},
		{"plan", "[-o plan.svg] [-names] [-splays] [-walls=false] [-width px] <file.svy>", "draw the survey from above as SVG", planTool},
		{"elevation", "[-o elevation.svg] [-names] [-splays] [-walls=false] [-width px] <file.svy>", "draw the extended elevation as SVG", elevationTool},
		{"export", "[-format csv|dxf] [-o file] [-splays] <file.svy>", "write the stations as CSV or the centre line as DXF", exportTool},
		{"calib", "[-legs] <course.svy>", "work out instrument corrections from a calibration course", calibTool},
	}
}

// describe prints one command's synopsis and its flags.
func describe(w io.Writer, t tool) {
	fmt.Fprintf(w, "usage: clinoline %s %s\n\n%s.\n", t.name, t.args, strings.ToUpper(t.about[:1])+t.about[1:])
	fs := flag.NewFlagSet(t.name, flag.ContinueOnError)
	t.flags(fs)
	var b strings.Builder
	fs.SetOutput(&b)
	fs.PrintDefaults()
	if b.Len() > 0 {
		fmt.Fprintf(w, "\noptions:\n%s", b.String())
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: clinoline <command> [options] <file.svy>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	for _, t := range tools {
		fmt.Fprintf(w, "  %-10s %s\n", t.name, t.about)
	}
	fmt.Fprintln(w, "  version    print the version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, `A file of "-" is read from standard input. Run "clinoline help <command>"`)
	fmt.Fprintln(w, "for a command's options.")
}

// Run runs one command and returns the exit status.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return Usage
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		if len(args) == 1 {
			usage(stdout)
			return OK
		}
		for _, t := range tools {
			if t.name == args[1] {
				describe(stdout, t)
				return OK
			}
		}
		fmt.Fprintf(stderr, "clinoline: no help for %q\n", args[1])
		return Usage
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, "clinoline", Version)
		return OK
	}
	for _, t := range tools {
		if t.name != args[0] {
			continue
		}
		fs := flag.NewFlagSet("clinoline "+t.name, flag.ContinueOnError)
		fs.SetOutput(stderr)
		fs.Usage = func() {
			fmt.Fprintf(stderr, "usage: clinoline %s %s\n", t.name, t.args)
			fs.PrintDefaults()
		}
		run := t.flags(fs)
		if err := fs.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return OK
			}
			return Usage
		}
		e := &env{stdin: stdin, stdout: stdout, stderr: stderr, args: fs.Args()}
		err := run(e)
		var ue usageError
		switch {
		case err == nil:
			return OK
		case errors.As(err, &ue):
			fmt.Fprintf(stderr, "clinoline %s: %v\n", t.name, err)
			fs.Usage()
			return Usage
		default:
			for _, line := range strings.Split(err.Error(), "\n") {
				fmt.Fprintf(stderr, "clinoline %s: %s\n", t.name, line)
			}
			return Problems
		}
	}
	fmt.Fprintf(stderr, "clinoline: unknown command %q\n\n", args[0])
	usage(stderr)
	return Usage
}

// oneFile insists on a single file argument.
func (e *env) oneFile() (string, error) {
	if len(e.args) != 1 {
		return "", usageError{"expected one survey file"}
	}
	return e.args[0], nil
}

func (e *env) read(name string) (string, error) {
	var b []byte
	var err error
	if name == "-" {
		b, err = io.ReadAll(e.stdin)
	} else {
		b, err = os.ReadFile(name)
	}
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// load reads, parses and builds the network of the one file argument.
func (e *env) load() (*network.Network, error) {
	_, n, err := e.loadBoth()
	return n, err
}

// loadBoth is load for commands that need the parsed file as well.
func (e *env) loadBoth() (*svy.Survey, *network.Network, error) {
	name, err := e.oneFile()
	if err != nil {
		return nil, nil, err
	}
	text, err := e.read(name)
	if err != nil {
		return nil, nil, err
	}
	// includes are found from the file's own folder; from standard input,
	// from the current one
	dir, shown := filepath.Dir(name), filepath.Base(name)
	if name == "-" {
		dir, shown = ".", "stdin"
	}
	root, err := svy.ParseWith(os.DirFS(dir), shown, text)
	if err != nil {
		return nil, nil, err
	}
	n, err := network.Build(root)
	if err != nil {
		return nil, nil, err
	}
	return root, n, nil
}

// table writes rows with each column padded to its widest cell. Columns
// listed in right are aligned to the right, for numbers.
func table(w io.Writer, rows [][]string, right ...int) {
	var widths []int
	for _, r := range rows {
		for i, c := range r {
			if i >= len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], len([]rune(c)))
		}
	}
	isRight := map[int]bool{}
	for _, i := range right {
		isRight[i] = true
	}
	for _, r := range rows {
		cells := make([]string, len(r))
		for i, c := range r {
			pad := strings.Repeat(" ", widths[i]-len([]rune(c)))
			if isRight[i] {
				cells[i] = pad + c
			} else {
				cells[i] = c + pad
			}
		}
		fmt.Fprintln(w, strings.TrimRight(strings.Join(cells, "  "), " "))
	}
}
