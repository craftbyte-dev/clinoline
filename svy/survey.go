package svy

import (
	"errors"
	"math"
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
	Marks   []Mark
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
	// Convergence is the angle from true north to grid north, east
	// positive, and GridScale the projection's scale factor, which plan
	// distances are multiplied by. Zero means 1.
	Convergence float64
	GridScale   float64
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
	Back *shot.Reading
	// Depths holds the depth gauge readings at From and To on a diving
	// leg, in metres below the surface, which give the leg its slope.
	Depths *[2]float64
	// Offset is the displacement of a cartesian leg, given directly.
	Offset *geom.Vec3
	// Counts holds a topofil counter's readings at From and To, in metres;
	// the leg is their difference.
	Counts   *[2]float64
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
	if l.Offset != nil {
		sd := s.SD.WithDefaults().Tape
		v := sd*sd + 1e-6
		return Reduced{Vector: *l.Offset, Cov: geom.Diagonal(v, v, v), Reading: l.Fore}, nil
	}
	r := s.Cal.Correct(l.Fore)
	if l.Counts != nil {
		// the counter's zero cancels in the difference; only its scale
		// matters, and the tape's calibration does not apply at all
		c := s.Cal[shot.Counter]
		r.Tape = c.Apply(l.Counts[1]) - c.Apply(l.Counts[0])
	}
	var b shot.Backsight
	if l.Back != nil {
		r, b = shot.Merge(r, s.Cal.CorrectBack(*l.Back), s.Back)
	}
	sd := s.SD
	averaged := b
	if l.Depths != nil {
		gauge := s.Cal[shot.Depth]
		rise := gauge.Apply(l.Depths[0]) - gauge.Apply(l.Depths[1])
		r.Clino = measure.Clino{Degrees: slope(rise, r.Tape)}
		// the slope is only as good as the two gauge readings
		h := math.Max(r.Tape*math.Cos(r.Clino.Degrees*math.Pi/180), 0.1)
		sd = sd.WithDefaults()
		sd.Clino = math.Sqrt2 * sd.Depth / h * 180 / math.Pi
		averaged.ClinoCompared = false
	}
	decl, err := s.DeclinationNow()
	if err != nil {
		return Reduced{}, err
	}
	// magnetic to true by the declination, then true to grid
	turn := decl - s.Convergence
	v, err := r.Vector(turn)
	if err != nil {
		return Reduced{}, err
	}
	cov := shot.Covariance(r, measure.Normalise(r.Compass+turn), sd, averaged)
	if k := s.GridScale; k != 0 && k != 1 {
		v.E, v.N = v.E*k, v.N*k
		g := geom.Diagonal(k, k, 1)
		cov = g.Mul(cov).Mul(g)
	}
	return Reduced{Vector: v, Cov: cov, Reading: r, Backsight: b}, nil
}

// slope is the inclination of a leg of the given length that rises by
// rise metres, held to vertical when the gauge says more than the tape.
func slope(rise, tape float64) float64 {
	if tape <= 0 {
		return 0
	}
	return math.Asin(math.Max(-1, math.Min(1, rise/tape))) * 180 / math.Pi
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
