package cli

import (
	"bytes"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/render"
)

func exportTool(fs *flag.FlagSet) func(*env) error {
	format := fs.String("format", "", "csv for the stations or dxf for the centre line; taken from -o when not given")
	out := fs.String("o", "", "write to this `file` instead of standard output")
	names := fs.Bool("names", true, "label the stations in a DXF")
	splays := fs.Bool("splays", false, "include splay legs and their ends")
	return func(e *env) error {
		f := strings.ToLower(*format)
		if f == "" {
			f = strings.TrimPrefix(strings.ToLower(filepath.Ext(*out)), ".")
		}
		if f != "csv" && f != "dxf" {
			return usageError{fmt.Sprintf("cannot export as %q: use -format csv or -format dxf", f)}
		}
		n, err := e.load()
		if err != nil {
			return err
		}
		res, err := adjust.Adjust(n)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if f == "csv" {
			err = render.CSV(&buf, n, res.At, *splays)
		} else {
			err = render.DXF(&buf, n, res.At, *names, *splays)
		}
		if err != nil {
			return err
		}
		return e.emit(*out, buf.Bytes())
	}
}
