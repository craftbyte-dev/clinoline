package cli

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/render"
)

func planTool(fs *flag.FlagSet) func(*env) error {
	out := fs.String("o", "", "write the drawing to this `file` instead of standard output")
	names := fs.Bool("names", false, "label the stations")
	splays := fs.Bool("splays", false, "draw the splay legs")
	walls := fs.Bool("walls", true, "fill in the passage from the wall measurements")
	width := fs.Float64("width", 800, "page width in pixels")
	return func(e *env) error {
		if *out != "" && !strings.EqualFold(filepath.Ext(*out), ".svg") {
			return usageError{"the drawing is SVG, so its file should end in .svg"}
		}
		root, n, err := e.loadBoth()
		if err != nil {
			return err
		}
		res, err := adjust.Adjust(n)
		if err != nil {
			return err
		}
		w, problems := passage.Collect(root, n)
		for _, p := range problems {
			fmt.Fprintf(e.stderr, "warning: %v\n", p)
		}
		title := root.Name
		if len(root.Surveys) == 1 && len(root.Legs) == 0 {
			title = root.Surveys[0].Name
		}
		opt := render.Options{Width: *width, Title: title, Names: *names, Splays: *splays, Walls: *walls}
		var buf bytes.Buffer
		if err := render.Plan(&buf, n, res.At, passage.Outlines(n, res.At, w), opt); err != nil {
			return err
		}
		return e.emit(*out, buf.Bytes())
	}
}

// emit writes a finished file to the named path, or to standard output
// when there is none.
func (e *env) emit(path string, b []byte) error {
	if path == "" {
		_, err := e.stdout.Write(b)
		return err
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(e.stderr, "wrote %s\n", path)
	return nil
}
