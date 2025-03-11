package svy_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

func TestUnitsApplyToFollowingRows(t *testing.T) {
	root := parse(t, `
a b 10 0 0
units tape feet
units compass grads
units clino percent
b c 10 100 100
`)
	first, second := root.Legs[0], root.Legs[1]
	if first.Fore.Tape != 10 || first.Settings.Units.Tape != measure.Metres {
		t.Errorf("the first leg changed: %+v", first.Fore)
	}
	if math.Abs(second.Fore.Tape-3.048) > tol || math.Abs(second.Fore.Compass-90) > tol || math.Abs(second.Fore.Clino.Degrees-45) > tol {
		t.Errorf("second leg %+v", second.Fore)
	}
	u := second.Settings.Units
	if u.BackCompass != measure.Grads || u.BackClino != measure.Percent {
		t.Errorf("back units did not follow: %+v", u)
	}
}

func TestUnitsBackOnlyAndSeveral(t *testing.T) {
	root := parse(t, "units backcompass mils\nunits depth counter feet\na b 1 10/3200 0/0\n")
	l := root.Legs[0]
	u := l.Settings.Units
	if u.Compass != measure.Degrees || u.BackCompass != measure.Mils || u.Depth != measure.Feet || u.Counter != measure.Feet {
		t.Errorf("units %+v", u)
	}
	if math.Abs(l.Back.Compass-180) > tol {
		t.Errorf("back compass %v", l.Back.Compass)
	}
	root = parse(t, "units backclino grads\na b 1 10 0/10\n")
	if l := root.Legs[0]; math.Abs(l.Back.Clino.Degrees-9) > tol || l.Settings.Units.Clino != measure.Degrees {
		t.Errorf("back clino %+v", l.Back)
	}
}

func TestUnitsScopeToSurvey(t *testing.T) {
	root := parse(t, "survey a\n units tape feet\n x y 10 0 0\nend\nb c 10 0 0\n")
	if got := root.Legs[0].Fore.Tape; got != 10 {
		t.Errorf("units leaked out of the survey: %v", got)
	}
	if got := root.Surveys[0].Legs[0].Fore.Tape; math.Abs(got-3.048) > tol {
		t.Errorf("inner tape %v", got)
	}
}

func TestCalibrate(t *testing.T) {
	root := parse(t, `
units compass grads
calibrate compass zero 2
calibrate tape zero 0.1 scale 1.01
calibrate clino scale 1.0 zero -1
a b 10.1 100 3
`)
	l := root.Legs[0]
	cal := l.Settings.Cal
	if math.Abs(cal[shot.Compass].Zero-1.8) > tol {
		t.Errorf("compass zero stored as %v degrees", cal[shot.Compass].Zero)
	}
	r, err := l.Reduce()
	if err != nil {
		t.Fatal(err)
	}
	v := r.Vector
	if math.Abs(v.Len()-10.1) > 1e-9 || math.Abs(v.Bearing()-88.2) > 1e-9 || math.Abs(v.Inclination()-4) > 1e-9 {
		t.Errorf("reduced %v long %v at %v", v.Len(), v.Bearing(), v.Inclination())
	}
	root = parse(t, "units tape feet\ncalibrate tape zero 1\na b 11 0 0\n")
	if got := root.Legs[0].Settings.Cal[shot.Tape].Zero; math.Abs(got-0.3048) > tol {
		t.Errorf("a one foot zero is %v m", got)
	}
}

func TestCalibrateConvertsEveryQuantity(t *testing.T) {
	root := parse(t, `
units depth counter feet
units backcompass backclino grads
calibrate depth zero 1
calibrate counter zero 1
calibrate backcompass zero 10
calibrate backclino zero 10
a b 1 0 0
`)
	cal := root.Legs[0].Settings.Cal
	for q, want := range map[shot.Quantity]float64{shot.Depth: 0.3048, shot.Counter: 0.3048, shot.BackCompass: 9, shot.BackClino: 9} {
		if math.Abs(cal[q].Zero-want) > tol {
			t.Errorf("%v zero %v, want %v", q, cal[q].Zero, want)
		}
	}
}

func TestDeclination(t *testing.T) {
	root := parse(t, "declination -2.5\na b 10 2.5 0\n")
	r, err := root.Legs[0].Reduce()
	if v := r.Vector; err != nil || !v.Near(geom.Vec3{N: 10}, 1e-9) {
		t.Errorf("got %v %v", r.Vector, err)
	}
}

func TestBacksAndTolerance(t *testing.T) {
	root := parse(t, `
backs corrected compass
tolerance compass 3 clino 1
a b 10 100/102.5 0/0
backs corrected
b c 10 100/100 5/5
backs plain clino
c d 10 100/100 5/-5
backs plain
d e 10 100/280 5/-5
`)
	b := root.Legs[0].Settings.Back
	if !b.CorrectedCompass || b.CorrectedClino || b.CompassTolerance != 3 || b.ClinoTolerance != 1 {
		t.Errorf("first options %+v", b)
	}
	if r, _ := root.Legs[0].Reduce(); r.Backsight.Exceeds {
		t.Errorf("2.5 within a 3 degree tolerance failed: %+v", r.Backsight)
	}
	if b := root.Legs[1].Settings.Back; !b.CorrectedCompass || !b.CorrectedClino {
		t.Errorf("second options %+v", b)
	}
	if b := root.Legs[2].Settings.Back; !b.CorrectedCompass || b.CorrectedClino {
		t.Errorf("third options %+v", b)
	}
	for _, l := range root.Legs[1:] {
		if r, _ := l.Reduce(); r.Backsight.Exceeds {
			t.Errorf("leg at line %d disagreed: %+v", l.Pos.Line, r.Backsight)
		}
	}
	root = parse(t, "tolerance clino 4\na b 1 0 0\n")
	if b := root.Legs[0].Settings.Back; b.ClinoTolerance != 4 || b.CompassTolerance != 0 {
		t.Errorf("clino only %+v", b)
	}
}

func TestSettingsProblems(t *testing.T) {
	parseErr(t, "units feet\n", 1, 1, "quantities and a unit")
	parseErr(t, "units tape angle feet\n", 1, 12, "unknown quantity")
	parseErr(t, "units tape compass feet\n", 1, 7, "cannot share")
	parseErr(t, "units tape fathoms\n", 1, 12, "unknown length unit")
	parseErr(t, "units compass radians\n", 1, 15, "unknown angle unit")
	parseErr(t, "units backcompass percent\n", 1, 7, "percent")
	parseErr(t, "units clino mils\n", 1, 7, "mils")
	parseErr(t, "calibrate compass\n", 1, 1, "zero, scale or both")
	parseErr(t, "calibrate altimeter zero 1\n", 1, 11, "unknown quantity")
	parseErr(t, "calibrate tape zero 1 zero 2\n", 1, 23, "twice")
	parseErr(t, "calibrate tape zero x\n", 1, 21, "not a number")
	parseErr(t, "calibrate tape zero Inf\n", 1, 21, "not a number")
	parseErr(t, "calibrate tape scale 3\n", 1, 22, "not a calibration")
	parseErr(t, "calibrate tape offset 1\n", 1, 16, "expected zero or scale")
	parseErr(t, "declination\n", 1, 1, "one angle")
	parseErr(t, "declination 95\n", 1, 13, "between -90 and 90")
	parseErr(t, "declination NaN\n", 1, 13, "between -90 and 90")
	parseErr(t, "backs\n", 1, 1, "corrected or plain")
	parseErr(t, "backs reversed\n", 1, 7, "expected corrected or plain")
	parseErr(t, "backs corrected tape\n", 1, 17, "expected compass or clino")
	parseErr(t, "tolerance compass\n", 1, 1, "compass, clino or both")
	parseErr(t, "tolerance compass 0\n", 1, 19, "between 0 and 45")
	parseErr(t, "tolerance tape 2\n", 1, 11, "expected compass or clino")
}
