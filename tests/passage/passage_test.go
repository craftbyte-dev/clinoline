package passage_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/adjust"
	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/svy"
)

func load(t *testing.T, src string) (*svy.Survey, *network.Network, []geom.Vec3) {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := adjust.Adjust(n)
	if err != nil {
		t.Fatal(err)
	}
	return root, n, r.At
}

func TestWallsDirective(t *testing.T) {
	root, _, _ := load(t, "a b 10 0 0\nwalls a 1.2 0.8 2.5 0.3\nunits tape feet\nwalls b 10 - 0 5\n")
	w := root.Walls
	if len(w) != 2 {
		t.Fatalf("walls %+v", w)
	}
	if w[0].Left != 1.2 || w[0].Right != 0.8 || w[0].Up != 2.5 || w[0].Down != 0.3 || w[0].Has != [4]bool{true, true, true, true} {
		t.Errorf("first %+v", w[0])
	}
	if math.Abs(w[1].Left-3.048) > 1e-9 || w[1].Has[1] || w[1].Right != 0 || !w[1].Has[2] || math.Abs(w[1].Down-1.524) > 1e-9 {
		t.Errorf("second %+v", w[1])
	}
}

func TestWallsProblems(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"walls a 1 2 3\n", "left, right, up and down"},
		{"walls a! 1 2 3 4\n", "not a station name"},
		{"walls a 1 x 3 4\n", "length"},
		{"walls a 1 2 300 4\n", "too far for a wall"},
		{"walls a 1 2 3 4\nwalls a 1 2 3 4\n", "already has walls at 1:1"},
	} {
		if _, err := svy.Parse("t.svy", c.src); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q gave %v", c.src, err)
		}
	}
}

func TestCollect(t *testing.T) {
	root, n, _ := load(t, "a b 10 0 0\nequate b c\nwalls a 1 1 1 1\nwalls b 1 1 1 1\nwalls c 2 2 2 2\nwalls zz 1 1 1 1\n")
	got, problems := passage.Collect(root, n)
	if len(got) != 2 {
		t.Errorf("collected %+v", got)
	}
	if len(problems) != 2 || !strings.Contains(problems[0].Msg, "again under another name") || !strings.Contains(problems[1].Msg, "zz, which no leg reaches") {
		t.Errorf("problems %v", problems)
	}
	if problems[1].Pos.Line != 6 {
		t.Errorf("position %v", problems[1].Pos)
	}
}

func TestOutlineOfAStraightPassage(t *testing.T) {
	root, n, at := load(t, "fix a 0 0 0\na b 10 0 0\nb c 10 0 0\nwalls a 1 2 0 0\nwalls b 1 2 0 0\nwalls c 1 - 0 0\n")
	walls, _ := passage.Collect(root, n)
	outs := passage.Outlines(n, at, walls)
	if len(outs) != 1 {
		t.Fatalf("outlines %+v", outs)
	}
	o := outs[0]
	// walking north the left wall is to the west
	if !o.Left[0].Near(geom.Vec3{E: -1}, 1e-9) || !o.Right[1].Near(geom.Vec3{E: 2, N: 10}, 1e-9) {
		t.Errorf("left %v right %v", o.Left, o.Right)
	}
	if !o.Right[2].Near(geom.Vec3{N: 20}, 1e-9) {
		t.Errorf("a missing right wall should sit on the centre line: %v", o.Right[2])
	}
	poly := o.Polygon()
	if len(poly) != 6 || poly[2] != o.Left[2] || poly[3] != o.Right[2] || poly[5] != o.Right[0] {
		t.Errorf("polygon %v", poly)
	}
}

func TestSectionsFaceTheBisector(t *testing.T) {
	_, n, at := load(t, "fix a 0 0 0\na b 10 0 0\nb c 10 90 0\n")
	walls := map[int]svy.Walls{}
	b, _ := n.Lookup("b")
	walls[b] = svy.Walls{Left: 1, Right: 1}
	o := passage.Outlines(n, at, walls)[0]
	f := o.Facing[1]
	if !f.Near(geom.Vec3{E: math.Sqrt2 / 2, N: math.Sqrt2 / 2}, 1e-9) {
		t.Errorf("facing %v", f)
	}
	if !o.Left[1].Near(geom.Vec3{E: -math.Sqrt2 / 2, N: 10 + math.Sqrt2/2}, 1e-9) {
		t.Errorf("left wall at the bend %v", o.Left[1])
	}
}

func TestVerticalLegsBorrowADirection(t *testing.T) {
	_, n, at := load(t, "fix a 0 0 0\na b 10 90 0\nb c 8 - DOWN\nc d 5 90 0\n")
	o := passage.Outlines(n, at, nil)[0]
	for i, f := range o.Facing {
		if !f.Near(geom.Vec3{E: 1}, 1e-9) {
			t.Errorf("station %d faces %v", i, f)
		}
	}
	_, n, at = load(t, "fix a 0 0 0\na b 8 - DOWN\nb c 5 0 0\n")
	if f := passage.Outlines(n, at, nil)[0].Facing[0]; !f.Near(geom.Vec3{N: 1}, 1e-9) {
		t.Errorf("a shaft at the start faces %v", f)
	}
}

func TestPassageThatDoublesBack(t *testing.T) {
	_, n, at := load(t, "fix a 0 0 0\na b 10 0 0\nb c 5 180 0\n")
	o := passage.Outlines(n, at, nil)[0]
	if f := o.Facing[1]; f.Len() < 0.99 {
		t.Errorf("the turn back has no facing: %v", f)
	}
}

func TestArea(t *testing.T) {
	w := svy.Walls{Left: 1, Right: 1, Up: 1, Down: 1, Has: [4]bool{true, true, true, true}}
	if got := passage.Area(w); math.Abs(got-math.Pi) > 1e-12 {
		t.Errorf("area %v", got)
	}
	w.Has[3] = false
	if passage.Area(w) != 0 {
		t.Error("a part measured section has an area")
	}
}
