package cli

import (
	"fmt"
	"io"
)

// directive is one line of the format reference.
type directive struct {
	keyword, form, about string
}

// reference describes every directive the reader understands. The tests
// check it against the parser, so a new directive cannot go undescribed.
var reference = []directive{
	{"survey", "survey <name> ... end [<name>]", "a block of survey; its stations are known outside as name.station"},
	{"end", "end [<name>]", "close the block opened by survey"},
	{"include", `include "<file>"`, "read another file here, relative to this one"},
	{"fix", "fix <station> <east> <north> <height>", "hold a station at a known position, in metres"},
	{"equate", "equate <station> <station> ...", "say that several names are one point"},
	{"data", "data normal|diving|cartesian|topofil [<fields>]", "set the kind of row and the order of its fields"},
	{"units", "units <quantities> <unit>", "metres, feet or yards for lengths; degrees, grads, mils or percent for angles"},
	{"calibrate", "calibrate <quantity> [zero <z>] [scale <s>]", "correct an instrument: (reading - zero) * scale"},
	{"sd", "sd tape|compass|clino|depth <value> ...", "standard deviation of a reading, used to weight the legs"},
	{"declination", "declination <degrees>|auto", "turn magnetic bearings to true north, east positive"},
	{"magnetic", "magnetic <date> <degrees>", "an entry of the table declination auto looks up"},
	{"grid", "grid convergence <degrees> | grid scale <factor>", "turn to grid north and scale plan lengths for a map projection"},
	{"backs", "backs corrected|plain [compass] [clino]", "how the back instruments are read"},
	{"tolerance", "tolerance compass <degrees> clino <degrees>", "how far back readings may differ from fore readings"},
	{"flags", "flags splay|duplicate|surface ... | flags none", "mark the legs that follow as not counting to the length"},
	{"date", "date <first> [<last>]", "when the survey was done, as YYYY-MM-DD"},
	{"team", `team "<name>" [<roles>]`, "who was on the trip, and what they did"},
	{"walls", "walls <station> <left> <right> <up> <down>", "passage dimensions at a station, - for one not measured"},
	{"extend", "extend left|right|reverse <station>", "which way the extended elevation runs on from a station"},
	{"mark", `mark <kind> <station> ["<note>"]`, "an entrance, lead, dig, aven, sump or choke, or closed to retire one"},
}

// writeReference prints the format reference.
func writeReference(w io.Writer) {
	fmt.Fprintln(w, "A survey file is read a line at a time. # starts a comment. A line")
	fmt.Fprintln(w, "starting with one of the words below is a directive; any other line is")
	fmt.Fprintln(w, "a row of readings, normally: from to tape compass clino. Write fore and")
	fmt.Fprintln(w, "back readings as 041/221, a plumbed leg as - UP or - DOWN, and a splay")
	fmt.Fprintln(w, "to an unnamed point with - as the to station.")
	fmt.Fprintln(w)
	for _, d := range reference {
		fmt.Fprintf(w, "  %s\n      %s\n", d.form, d.about)
	}
}
