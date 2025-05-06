package shot_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
	"github.com/craftbyte-dev/clinoline/shot"
)

func TestMergeAverages(t *testing.T) {
	got, b := shot.Merge(reading(10, 40, -5), reading(10, 221, 6), shot.BackOptions{})
	if math.Abs(got.Compass-40.5) > tol || math.Abs(got.Clino.Degrees+5.5) > tol {
		t.Errorf("merged %+v", got)
	}
	if b.Exceeds || !b.CompassCompared || !b.ClinoCompared {
		t.Errorf("backsight %+v", b)
	}
	if math.Abs(b.CompassDiff-1) > tol || math.Abs(b.ClinoDiff+1) > tol {
		t.Errorf("differences %+v", b)
	}
}

func TestMergeAcrossNorth(t *testing.T) {
	got, b := shot.Merge(reading(5, 359, 0), reading(5, 181, 0), shot.BackOptions{})
	if math.Abs(got.Compass) > tol {
		t.Errorf("359 and a back of 181 merge to %v", got.Compass)
	}
	if math.Abs(b.CompassDiff-2) > tol {
		t.Errorf("difference %v", b.CompassDiff)
	}
	got, _ = shot.Merge(reading(5, 1, 0), reading(5, 180, 0), shot.BackOptions{})
	if math.Abs(got.Compass-0.5) > tol {
		t.Errorf("1 and a back of 180 merge to %v", got.Compass)
	}
	got, _ = shot.Merge(reading(5, 0.5, 0), reading(5, 179, 0), shot.BackOptions{})
	if math.Abs(got.Compass-359.75) > tol {
		t.Errorf("0.5 and a back of 179 merge to %v", got.Compass)
	}
}

func TestMergeCorrectedInstruments(t *testing.T) {
	opt := shot.BackOptions{CorrectedCompass: true, CorrectedClino: true}
	got, b := shot.Merge(reading(5, 100, 10), reading(5, 101, 11), opt)
	if math.Abs(got.Compass-100.5) > tol || math.Abs(got.Clino.Degrees-10.5) > tol || b.Exceeds {
		t.Errorf("merged %+v, %+v", got, b)
	}
	// a corrected back read as if it were plain is a full reversal out
	_, b = shot.Merge(reading(5, 100, 10), reading(5, 101, 11), shot.BackOptions{})
	if !b.Exceeds || math.Abs(math.Abs(b.CompassDiff)-179) > tol {
		t.Errorf("plain options on a corrected back gave %+v", b)
	}
}

func TestMergeTolerance(t *testing.T) {
	_, b := shot.Merge(reading(5, 100, 0), reading(5, 283, 0), shot.BackOptions{})
	if !b.Exceeds {
		t.Errorf("a 3 degree compass disagreement passed: %+v", b)
	}
	_, b = shot.Merge(reading(5, 100, 0), reading(5, 283, 0), shot.BackOptions{CompassTolerance: 3.5})
	if b.Exceeds {
		t.Errorf("3 degrees failed a 3.5 tolerance: %+v", b)
	}
	_, b = shot.Merge(reading(5, 100, 4), reading(5, 280, -1), shot.BackOptions{ClinoTolerance: 2})
	if !b.Exceeds {
		t.Errorf("a 3 degree clino disagreement passed: %+v", b)
	}
	if got := b.String(); got != "compass +0.0 clino -3.0" {
		t.Errorf("String = %q", got)
	}
}

func TestMergePlumbed(t *testing.T) {
	up := shot.Reading{Tape: 6, Clino: measure.Clino{Degrees: 90, Plumb: measure.PlumbUp}}
	down := shot.Reading{Tape: 6, Clino: measure.Clino{Degrees: -90, Plumb: measure.PlumbDown}}
	got, b := shot.Merge(up, down, shot.BackOptions{})
	if b.Exceeds || got.Clino.Plumb != measure.PlumbUp {
		t.Errorf("up with a back of down: %+v %+v", got, b)
	}
	_, b = shot.Merge(up, up, shot.BackOptions{})
	if !b.Exceeds {
		t.Errorf("up with a back of up passed: %+v", b)
	}
	_, b = shot.Merge(up, reading(6, 10, -40), shot.BackOptions{})
	if !b.Exceeds {
		t.Errorf("up with an inclined back passed: %+v", b)
	}
}

func TestMergeVerticalIgnoresCompass(t *testing.T) {
	_, b := shot.Merge(reading(6, 10, 90), reading(6, 100, -90), shot.BackOptions{})
	if b.Exceeds {
		t.Errorf("compass on a vertical leg was judged: %+v", b)
	}
}

func TestMergeOneSidedCompass(t *testing.T) {
	fore := shot.Reading{Tape: 3, Clino: measure.Clino{Degrees: 5}}
	got, b := shot.Merge(fore, reading(3, 10, -5), shot.BackOptions{})
	if !got.HasCompass || math.Abs(got.Compass-190) > tol || b.CompassCompared {
		t.Errorf("back compass only: %+v %+v", got, b)
	}
	got, _ = shot.Merge(fore, reading(3, 10, -5), shot.BackOptions{CorrectedCompass: true})
	if math.Abs(got.Compass-10) > tol {
		t.Errorf("corrected back compass only: %+v", got)
	}
	got, b = shot.Merge(reading(3, 10, 5), shot.Reading{Tape: 3, Clino: measure.Clino{Degrees: -5}}, shot.BackOptions{})
	if math.Abs(got.Compass-10) > tol || b.CompassCompared {
		t.Errorf("fore compass only: %+v %+v", got, b)
	}
}

func TestBacksightStringHasNoNegativeZero(t *testing.T) {
	_, b := shot.Merge(reading(5, 10, 0), reading(5, 195, -0.01), shot.BackOptions{})
	if got := b.String(); got != "compass +5.0 clino +0.0" {
		t.Errorf("String = %q", got)
	}
}
