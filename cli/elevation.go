package cli

import (
	"bytes"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/extend"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/render"
)

func elevationTool(fs *flag.FlagSet) func(*env) error {
	out := fs.String("o", "", "write the drawing to this `file` instead of standard output")
	names := fs.Bool("names", false, "label the stations")
	splays := fs.Bool("splays", false, "draw the splay legs")
	walls := fs.Bool("walls", true, "fill in the roof and floor from the wall measurements")
	width := fs.Float64("width", 800, "page width in pixels")
	facing := fs.String("facing", "", "draw a projected elevation looking along this `bearing` instead of unrolling the cave")
	return func(e *env) error {
		var look float64
		if *facing != "" {
			b, err := measure.ParseBearing(*facing, measure.Degrees)
			if err != nil {
				return usageError{err.Error()}
			}
			look = b
		}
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
		dirs, more := extend.Collect(root, n)
		for _, p := range append(problems, more...) {
			fmt.Fprintf(e.stderr, "warning: %v\n", p)
		}
		el := extend.Lay(n, res.At, dirs)
		if *facing != "" {
			if len(dirs) > 0 {
				fmt.Fprintln(e.stderr, "note: a projected elevation does not use the extend lines")
			}
			el = extend.Project(res.At, look)
		}
		opt := render.Options{Width: *width, Title: title(root), Names: *names, Splays: *splays, Walls: *walls}
		var buf bytes.Buffer
		if err := render.Elevation(&buf, n, el, w, opt); err != nil {
			return err
		}
		return e.emit(*out, buf.Bytes())
	}
}
