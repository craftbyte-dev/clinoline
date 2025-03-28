// Package blunder looks for the legs most likely to hold a mistake: a
// reading copied wrong, a compass read from the wrong end, two stations
// swapped. Loops are what make a blunder visible, so only legs that lie
// on a loop can be judged.
package blunder

import (
	"math"
	"sort"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/shot"
)

// Kind names a way a single leg can be wrong.
type Kind int

const (
	// Unexplained means no single simple mistake on the leg accounts for
	// the gap.
	Unexplained Kind = iota
	CompassReversed
	ClinoSign
	StationsSwapped
	TapeMisread
	CompassMisread
)

func (k Kind) String() string {
	return [...]string{"unexplained", "compass read from the wrong end", "clino sign wrong", "stations swapped", "tape misread", "compass misread"}[k]
}

// Guess is the best single mistake found for one leg.
type Guess struct {
	Leg  int
	Kind Kind
	// By is the size of the mistake: metres for the tape, degrees for a
	// misread compass, and zero for the others.
	By float64
	// Left is how far the traverse would still miss with the mistake put
	// right, in metres.
	Left float64
}

// Suspect is a traverse whose readings disagree with the rest of the
// network.
type Suspect struct {
	Traverse network.Traverse
	// Gap is how far the traverse's own legs miss the place the rest of
	// the network puts its far end.
	Gap geom.Vec3
	// Score is the gap measured against the traverse's own uncertainty:
	// about 1 is normal, and much over 3 is a mistake.
	Score float64
	// Guesses holds the best explanation found on each of its legs,
	// best first.
	Guesses []Guess
}

// Find checks every traverse that lies on a loop and returns them worst
// first.
//
// Each traverse is judged by its standardised residual. The adjustment
// moves the traverse's far end by r against its own legs; how much of
// that is to be expected depends on how firmly the rest of the network
// holds the two ends, which is C - A Q A', the traverse's covariance less
// the covariance of the adjusted ends. The score is r measured against
// that, per coordinate, and the gap the rest of the network sees is
// -C (C - A Q A')^-1 r, which is what leaving the traverse out and
// adjusting again would give without doing it.
func Find(n *network.Network) ([]Suspect, error) {
	onLoop := map[int]bool{}
	for _, l := range n.Loops() {
		for _, s := range l.Steps {
			onLoop[s.Leg] = true
		}
	}
	res, err := adjust.Adjust(n)
	if err != nil {
		return nil, err
	}
	var out []Suspect
	for ti, t := range res.Traverses {
		if !onLoop[t.Steps[0].Leg] {
			continue
		}
		held := geom.Mat3{}
		if t.From != t.To {
			held = res.Cov(t.From, t.From).Add(res.Cov(t.To, t.To)).Sub(res.Cov(t.From, t.To)).Sub(res.Cov(t.To, t.From))
		}
		qvv := t.Cov.Sub(held)
		inv, err := qvv.Inverse()
		if err != nil {
			continue // nothing else holds this traverse
		}
		r := res.Misclosure[ti]
		gap := t.Cov.Apply(inv.Apply(r)).Neg()
		s := Suspect{Traverse: t, Gap: gap, Score: math.Sqrt(math.Max(0, inv.Quadratic(r)) / 3)}
		for _, step := range t.Steps {
			s.Guesses = append(s.Guesses, guess(n, step, gap))
		}
		sort.SliceStable(s.Guesses, func(i, j int) bool { return s.Guesses[i].Left < s.Guesses[j].Left })
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out, nil
}

// explained is how close, as a share of the gap, a fix must bring the
// traverse before it counts as the explanation.
const explained = 0.25

// guess tries each simple mistake on one leg of a traverse with the given
// gap, and keeps the one that leaves least.
func guess(n *network.Network, step network.Step, gap geom.Vec3) Guess {
	l := n.Legs[step.Leg]
	sign := 1.0
	if !step.Forward {
		sign = -1
	}
	v := l.Vector
	// what the leg should have been, so that the traverse closes
	want := v.Sub(gap.Scale(sign))
	best := Guess{Leg: step.Leg, Kind: Unexplained, Left: gap.Len()}
	try := func(k Kind, by float64, alt geom.Vec3) {
		left := alt.Sub(want).Len()
		if left < best.Left-1e-9 {
			best = Guess{Leg: step.Leg, Kind: k, By: by, Left: left}
		}
	}
	tape := v.Len()
	bearing, incl := v.Bearing(), v.Inclination()
	if v.HLen() > 1e-9 {
		try(CompassReversed, 0, shot.Vector(tape, bearing+180, incl))
	}
	if incl != 0 {
		try(ClinoSign, 0, shot.Vector(tape, bearing, -incl))
	}
	try(StationsSwapped, 0, v.Neg())
	if tape > 0 {
		u := v.Scale(1 / tape)
		d := want.Sub(v).Dot(u)
		if math.Abs(d) >= 0.05 && tape+d > 0 {
			try(TapeMisread, d, v.Add(u.Scale(d)))
		}
	}
	if v.HLen() > 1e-9 && want.HLen() > 1e-9 {
		turn := geom.Vec3{E: want.E, N: want.N}.Bearing() - bearing
		turn = math.Remainder(turn, 360)
		// near a half turn it is a reversed compass, which is tried above
		if math.Abs(turn) >= 5 && math.Abs(turn) <= 170 {
			try(CompassMisread, turn, shot.Vector(tape, bearing+turn, incl))
		}
	}
	if best.Left > explained*gap.Len() {
		best.Kind, best.By = Unexplained, 0
		best.Left = gap.Len()
	}
	return best
}
