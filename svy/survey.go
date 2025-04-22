package svy

import (
	"errors"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

// Survey is one survey block and the blocks nested inside it. The file
// itself is the root survey, which has no name.
type Survey struct {
	Name string
	// Path is the names from the root down to this survey, so a station
	// A1 in it is known everywhere as Path joined by dots, then A1.
	Path    []string
	Pos     Pos
	Surveys []*Survey
	Legs    []*Leg
	Fixes   []Fix
	Equates []Equate
	// Date is when the survey was done, inherited from the survey around
	// it unless it has its own date line.
	Date    Dates
	Team    []Member
	Walls   []Walls
	Extends []Extend
}

// Prefix is what this survey puts in front of its station names.
func (s *Survey) Prefix() string {
	if len(s.Path) == 0 {
		return ""
	}
	return strings.Join(s.Path, ".") + "."
}

// Walk calls fn on this survey and every survey inside it, parents first.
func (s *Survey) Walk(fn func(*Survey)) {
	fn(s)
	for _, c := range s.Surveys {
		c.Walk(fn)
	}
}

// AllLegs is every leg in this survey and the ones inside it, in file
// order within each survey and parents before children.
func (s *Survey) AllLegs() []*Leg {
	var out []*Leg
	s.Walk(func(x *Survey) { out = append(out, x.Legs...) })
	return out
}

// Settings is everything in force when a leg was read. Legs share a
// settings value until a directive changes it, and a change makes a copy,
// so a leg's settings never change once it has been read.
type Settings struct {
	Units       Units
	Cal         shot.Calibrations
	Back        shot.BackOptions
	Declination float64
	Order       Order
	Flags       Flags
	// SD is the standard deviation of each reading, used to weight the
	// leg when loops are closed.
	SD shot.SD
	// Date is the date of the survey the leg was read in.
	Date Dates
	// Magnetic is the declination table, and AutoDeclination is set when
	// the declination is to be looked up in it by date.
	Magnetic        []Magnetic
	AutoDeclination bool
}

// DeclinationNow is the declination that applies to legs read with these
// settings.
func (s *Settings) DeclinationNow() (float64, error) {
	if !s.AutoDeclination {
		return s.Declination, nil
	}
	if s.Date.IsZero() {
		return 0, errors.New("declination auto needs a date line before the readings")
	}
	return DeclinationAt(s.Magnetic, s.Date.Mid())
}

// Units are the graduations the readings were taken in.
type Units struct {
	Tape, Depth, Counter measure.LengthUnit
	Compass, BackCompass measure.AngleUnit
	Clino, BackClino     measure.AngleUnit
}

// Leg is one row of readings between two stations.
type Leg struct {
	From, To string
	Pos      Pos
	Fore     shot.Reading
	// Back is the reading taken from the other end, when there was one.
	Back     *shot.Reading
	Flags    Flags
	Settings *Settings
}

// Reduced is a leg after reduction.
type Reduced struct {
	// Vector is the displacement from From to To.
	Vector geom.Vec3
	// Cov is the covariance of Vector in square metres.
	Cov geom.Mat3
	// Reading is the corrected reading the vector came from, with any back
	// reading merged in and the bearing still magnetic.
	Reading   shot.Reading
	Backsight shot.Backsight
}

// Reduce corrects the leg for its instruments, merges any back reading,
// turns it to true north and works out how uncertain the result is.
func (l *Leg) Reduce() (Reduced, error) {
	s := l.Settings
	r := s.Cal.Correct(l.Fore)
	var b shot.Backsight
	if l.Back != nil {
		r, b = shot.Merge(r, s.Cal.CorrectBack(*l.Back), s.Back)
	}
	decl, err := s.DeclinationNow()
	if err != nil {
		return Reduced{}, err
	}
	v, err := r.Vector(decl)
	if err != nil {
		return Reduced{}, err
	}
	averaged := b.CompassCompared && b.ClinoCompared
	cov := shot.Covariance(r, measure.Normalise(r.Compass+decl), s.SD, averaged)
	return Reduced{Vector: v, Cov: cov, Reading: r, Backsight: b}, nil
}

// Equate says that several names are the same point in the cave, as where
// two surveys meet at a station each of them named.
type Equate struct {
	Stations []string
	Pos      Pos
}

// Fix holds a station at a known position, in metres.
type Fix struct {
	Station string
	At      geom.Vec3
	Pos     Pos
}
