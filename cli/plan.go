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
	"github.com/craftbyte-dev/clinoline/svy"
)

func planTool(fs *flag.FlagSet) func(*env) error {
	out := fs.String("o", "", "write the drawing to this `file` instead of standard output")
	names := fs.Bool("names", false, "label the stations")
	splays := fs.Bool("splays", false, "draw the splay legs")
	walls := fs.Bool("walls", true, "fill in the passage from the wall measurements")
	width := fs.Float64("width", 800, "page width in pixels")
	depth := fs.Bool("depth", false, "colour the centre line by height, with a key")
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
		opt := render.Options{Width: *width, Title: title(root), Names: *names, Splays: *splays, Walls: *walls, Depth: *depth}
		var buf bytes.Buffer
		if err := render.Plan(&buf, n, res.At, passage.Outlines(n, res.At, w), opt); err != nil {
			return err
		}
		return e.emit(*out, buf.Bytes())
	}
}

// title names a drawing after the survey when the file holds just one.
func title(root *svy.Survey) string {
	if len(root.Surveys) == 1 && len(root.Legs) == 0 {
		return root.Surveys[0].Name
	}
	return ""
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
