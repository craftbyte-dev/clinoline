package calib_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/calib"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/svy"
)

// marks are the true positions of a surface course.
var marks = []geom.Vec3{
	{E: 0, N: 0, Z: 0}, {E: 12, N: 5, Z: 1}, {E: 20, N: -8, Z: -2},
	{E: 3, N: -20, Z: 4}, {E: -15, N: -6, Z: -1}, {E: -9, N: 14, Z: 3},
}

// backs says how course() writes back readings.
type backs int

const (
	noBacks backs = iota
	plainBacks
	correctedBacks
)

// course writes the legs between the marks as instruments with the given
// errors would read them, with the declination given. Corrected back
// instruments read one degree high on both.
func course(compass, clino, tapeZero, tapeSlope, decl float64, mode backs) string {
	var b strings.Builder
	fmt.Fprintf(&b, "declination %g\n", decl)
	if mode == correctedBacks {
		b.WriteString("backs corrected\n")
	}
	for i, m := range marks {
		fmt.Fprintf(&b, "fix m%d %g %g %g\n", i, m.E, m.N, m.Z)
	}
	for i := range marks {
		j := (i + 1) % len(marks)
		v := marks[j].Sub(marks[i])
		bearing := math.Mod(v.Bearing()-decl+compass+360, 360)
		incl := v.Inclination() + clino
		tape := v.Len()*tapeSlope + tapeZero
		switch mode {
		case plainBacks:
			fmt.Fprintf(&b, "m%d m%d %.4f %.4f/%.4f %.4f/%.4f\n", i, j, tape, bearing, math.Mod(bearing+180, 360), incl, -v.Inclination()+clino)
		case correctedBacks:
			fmt.Fprintf(&b, "m%d m%d %.4f %.4f/%.4f %.4f/%.4f\n", i, j, tape, bearing, math.Mod(bearing+1, 360), incl, v.Inclination()+1)
		default:
			fmt.Fprintf(&b, "m%d m%d %.4f %.4f %.4f\n", i, j, tape, bearing, incl)
		}
	}
	b.WriteString("m0 x 5 0 0\n")
	return b.String()
}

func analyse(t *testing.T, src string) calib.Result {
	t.Helper()
	root, err := svy.Parse("c.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	legs, err := calib.Collect(root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := calib.Analyse(legs)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFindsEachInstrumentsError(t *testing.T) {
	r := analyse(t, course(1.5, -0.5, 0.02, 1.001, -2.1, plainBacks))
	if len(r.Legs) != 6 {
		t.Errorf("%d legs", len(r.Legs))
	}
	if math.Abs(r.Compass.Zero-1.5) > 0.001 || math.Abs(r.Clino.Zero+0.5) > 0.001 || r.Compass.N != 6 {
		t.Errorf("compass %+v clino %+v", r.Compass, r.Clino)
	}
	if math.Abs(r.BackCompass.Zero-1.5) > 0.001 || math.Abs(r.BackClino.Zero+0.5) > 0.001 {
		t.Errorf("back compass %+v back clino %+v", r.BackCompass, r.BackClino)
	}
	if math.Abs(r.Tape.Zero-0.02) > 0.001 || math.Abs(r.Tape.Scale-1/1.001) > 1e-5 {
		t.Errorf("tape %+v", r.Tape)
	}
	if r.Compass.SD > 0.01 || r.Tape.SD > 0.001 {
		t.Errorf("scatter on a perfect course: %+v %+v", r.Compass, r.Tape)
	}
	lines := r.Lines()
	for _, w := range []string{"calibrate compass zero 1.50\n", "calibrate clino zero -0.50\n", "calibrate backcompass zero 1.50\n", "calibrate tape zero 0.020 scale 0.9990\n"} {
		if !strings.Contains(lines, w) {
			t.Errorf("no %q in\n%s", w, lines)
		}
	}
}

func TestTheCorrectionsPutTheCourseRight(t *testing.T) {
	src := course(2, 1, 0.05, 0.998, 0, noBacks)
	r := analyse(t, src)
	root, err := svy.Parse("c.svy", r.Lines()+src)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range root.AllLegs()[:6] {
		got, err := l.Reduce()
		if err != nil {
			t.Fatal(err)
		}
		var i, j int
		fmt.Sscanf(l.From+" "+l.To, "m%d m%d", &i, &j)
		if want := marks[j].Sub(marks[i]); !got.Vector.Near(want, 0.003) {
			t.Errorf("%s to %s corrected to %v, want %v", l.From, l.To, got.Vector, want)
		}
	}
}

func TestCorrectedBackInstruments(t *testing.T) {
	r := analyse(t, course(0, 0, 0, 1, 0, correctedBacks))
	if r.BackCompass.N != 6 || math.Abs(r.BackCompass.Zero-1) > 0.001 || math.Abs(r.BackClino.Zero-1) > 0.001 {
		t.Errorf("back compass %+v back clino %+v", r.BackCompass, r.BackClino)
	}
	lines := r.Lines()
	if strings.Contains(lines, "calibrate compass") || !strings.Contains(lines, "calibrate backcompass zero 1.00") || !strings.Contains(lines, "calibrate backclino zero 1.00") {
		t.Errorf("lines\n%s", lines)
	}
}

func TestScatterIsReported(t *testing.T) {
	src := course(0, 0, 0, 1, 0, noBacks)
	// one leg read a degree out each way and 3 cm long
	src = strings.Replace(src, "m0 m1 13.0384 67.3801 4.3987", "m0 m1 13.0684 68.3801 5.3987", 1)
	r := analyse(t, src)
	if r.Compass.SD < 0.3 || r.Clino.SD < 0.3 || r.Tape.SD < 0.01 {
		t.Errorf("compass %+v clino %+v tape %+v\n%s", r.Compass, r.Clino, r.Tape, src)
	}
	if !strings.Contains(r.Lines(), "sd tape 0.0") || !strings.Contains(r.Lines(), " compass 0.") {
		t.Errorf("lines\n%s", r.Lines())
	}
}

func TestEqualLegsGiveOnlyATapeZero(t *testing.T) {
	src := "fix a 0 0 0\nfix b 10 0 0\nfix c 10 10 0\nfix d 0 10 0\n" +
		"a b 10.1 90 0\nb c 10.1 0 0\nc d 10.1 270 0\nd a 10.1 180 0\n"
	r := analyse(t, src)
	if r.Tape.Scale != 1 || math.Abs(r.Tape.Zero-0.1) > 1e-9 {
		t.Errorf("tape %+v", r.Tape)
	}
	if r.Lines() != "calibrate tape zero 0.100 scale 1.0000\n" {
		t.Errorf("lines\n%s", r.Lines())
	}
}

func TestTrueInstrumentsNeedNoLines(t *testing.T) {
	r := analyse(t, "fix a 0 0 0\nfix b 10 0 0\nfix c 10 10 5\na b 10 90 0\nb c 11.1803 0 26.5651\nc a 15 225 -19.4712\n")
	if strings.Contains(r.Lines(), "calibrate") {
		t.Errorf("lines\n%s", r.Lines())
	}
}

func TestTooFewLegs(t *testing.T) {
	root, _ := svy.Parse("c.svy", "fix a 0 0 0\nfix b 1 0 0\na b 1 90 0\nb c 1 0 0\n")
	legs, err := calib.Collect(root)
	if err != nil || len(legs) != 1 {
		t.Fatalf("legs %v, %v", legs, err)
	}
	if _, err := calib.Analyse(legs); !errors.Is(err, calib.ErrTooFew) {
		t.Errorf("got %v", err)
	}
	root, _ = svy.Parse("c.svy", "fix a 0 0 0\nfix b 1 0 0\ndeclination auto\nmagnetic 2020-01-01 1\ndate 2020-01-01\na b 1 90 0\n")
	root.Legs[0].Settings = &svy.Settings{AutoDeclination: true}
	if _, err := calib.Collect(root); err == nil {
		t.Error("an undated leg under declination auto was accepted")
	}
}
