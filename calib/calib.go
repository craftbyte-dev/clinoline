// Package calib works out instrument corrections from a calibration
// course: legs read between marks whose true positions are known, as
// clubs lay out on the surface before an expedition.
package calib

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Leg is one course leg: the reading as taken, before any calibration
// the file applies, and the true displacement between its marks.
type Leg struct {
	Source *svy.Leg
	Read   shot.Reading
	True   geom.Vec3
	// Declination turns the compass to the north the marks are fixed in.
	Declination float64
}

// Angle is the estimate for a compass or a clino: the zero error to take
// off every reading, and the scatter left once it is taken off.
type Angle struct {
	Zero, SD float64
	N        int
}

// Tape is the estimate for a tape: reading = true / Scale + Zero.
type Tape struct {
	Zero, Scale, SD float64
	N               int
}

// Result is what the course says about each instrument. An instrument
// with too few legs to judge has N below MinLegs.
type Result struct {
	Compass, Clino, BackCompass, BackClino Angle
	Tape                                   Tape
	Legs                                   []Leg
}

// MinLegs is the fewest legs that give a usable estimate.
const MinLegs = 3

// ErrTooFew is returned when the course has too few legs between known
// marks to say anything.
var ErrTooFew = errors.New("a calibration course needs at least three legs between fixed marks")

// Collect finds the legs whose ends are both fixed.
func Collect(root *svy.Survey) ([]Leg, error) {
	fixed := map[string]geom.Vec3{}
	root.Walk(func(s *svy.Survey) {
		for _, f := range s.Fixes {
			fixed[f.Station] = f.At
		}
	})
	var out []Leg
	for _, l := range root.AllLegs() {
		a, ok := fixed[l.From]
		b, ok2 := fixed[l.To]
		if !ok || !ok2 || l.Offset != nil || l.Depths != nil {
			continue
		}
		d, err := l.Settings.DeclinationNow()
		if err != nil {
			return nil, err
		}
		out = append(out, Leg{Source: l, Read: l.Fore, True: b.Sub(a), Declination: d})
	}
	return out, nil
}

// Analyse estimates the corrections from the course legs.
func Analyse(legs []Leg) (Result, error) {
	if len(legs) < MinLegs {
		return Result{}, ErrTooFew
	}
	r := Result{Legs: legs}
	var cd, kd, bcd, bkd []float64
	var reads, trues []float64
	for _, l := range legs {
		t := l.True
		reads, trues = append(reads, l.Read.Tape), append(trues, t.Len())
		backs := l.Source.Settings.Back
		if t.HLen() >= 1 && l.Read.HasCompass && !l.Read.Clino.IsVertical() {
			truth := measure.Normalise(t.Bearing() - l.Declination)
			cd = append(cd, measure.Difference(truth, l.Read.Compass))
			if b := l.Source.Back; b != nil && b.HasCompass {
				want := truth
				if !backs.CorrectedCompass {
					want = measure.Normalise(truth + 180)
				}
				bcd = append(bcd, measure.Difference(want, b.Compass))
			}
		}
		if t.Len() >= 1 && l.Read.Clino.Plumb == measure.NotPlumb {
			incl := t.Inclination()
			kd = append(kd, l.Read.Clino.Degrees-incl)
			if b := l.Source.Back; b != nil && b.Clino.Plumb == measure.NotPlumb {
				want := -incl
				if backs.CorrectedClino {
					want = incl
				}
				bkd = append(bkd, b.Clino.Degrees-want)
			}
		}
	}
	r.Compass = angle(cd)
	r.Clino = angle(kd)
	r.BackCompass = angle(bcd)
	r.BackClino = angle(bkd)
	r.Tape = tape(reads, trues)
	return r, nil
}

func angle(d []float64) Angle {
	a := Angle{N: len(d)}
	if len(d) == 0 {
		return a
	}
	for _, v := range d {
		a.Zero += v
	}
	a.Zero /= float64(len(d))
	if len(d) > 1 {
		var ss float64
		for _, v := range d {
			ss += (v - a.Zero) * (v - a.Zero)
		}
		a.SD = math.Sqrt(ss / float64(len(d)-1))
	}
	return a
}

// tape fits reading = slope * true + zero by least squares; the scale
// that corrects it is one over the slope.
func tape(reads, trues []float64) Tape {
	n := float64(len(reads))
	var sx, sy, sxx, sxy float64
	for i := range reads {
		x, y := trues[i], reads[i]
		sx, sy, sxx, sxy = sx+x, sy+y, sxx+x*x, sxy+x*y
	}
	t := Tape{N: len(reads), Scale: 1}
	den := n*sxx - sx*sx
	if den < 1e-9 {
		// every leg the same length: only a zero can be found
		t.Zero = (sy - sx) / n
	} else {
		slope := (n*sxy - sx*sy) / den
		t.Zero = (sy - slope*sx) / n
		t.Scale = 1 / slope
	}
	if len(reads) > 2 {
		var ss float64
		for i := range reads {
			e := (reads[i]-t.Zero)*t.Scale - trues[i]
			ss += e * e
		}
		t.SD = math.Sqrt(ss / float64(len(reads)-2))
	}
	return t
}

// Lines writes the result as the directives to paste into a survey file.
// Instruments with too few legs to judge are left out, and so is a
// correction too small to matter.
func (r Result) Lines() string {
	var b strings.Builder
	zero := func(name string, a Angle) {
		if a.N >= MinLegs && math.Abs(a.Zero) >= 0.05 {
			fmt.Fprintf(&b, "calibrate %s zero %.2f\n", name, a.Zero)
		}
	}
	zero("compass", r.Compass)
	zero("clino", r.Clino)
	zero("backcompass", r.BackCompass)
	zero("backclino", r.BackClino)
	if t := r.Tape; t.N >= MinLegs && (math.Abs(t.Zero) >= 0.005 || math.Abs(t.Scale-1) >= 0.0005) {
		fmt.Fprintf(&b, "calibrate tape zero %.3f scale %.4f\n", t.Zero, t.Scale)
	}
	// scatter is only worth stating when the course could measure it
	var sd []string
	if r.Tape.N >= MinLegs && r.Tape.SD >= 0.005 {
		sd = append(sd, fmt.Sprintf("tape %.3f", r.Tape.SD))
	}
	if r.Compass.N >= MinLegs && r.Compass.SD >= 0.1 {
		sd = append(sd, fmt.Sprintf("compass %.1f", r.Compass.SD))
	}
	if r.Clino.N >= MinLegs && r.Clino.SD >= 0.1 {
		sd = append(sd, fmt.Sprintf("clino %.1f", r.Clino.SD))
	}
	if len(sd) > 0 {
		fmt.Fprintf(&b, "sd %s\n", strings.Join(sd, " "))
	}
	return b.String()
}
