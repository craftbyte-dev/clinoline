package svy_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/craftbyte-dev/clinoline/svy"
)

var cave = fstest.MapFS{
	"cave.svy": {Data: []byte(`
fix e0 0 0 0
survey upper
  include "upper/entrance.svy"
  include upper\streamway.svy
end
`)},
	"upper/entrance.svy": {Data: []byte("units tape feet\ne0 1 10 0 0\n")},
	"upper/streamway.svy": {Data: []byte(`
survey stream
  /upper.1 s1 10 90 0
  include "../shared/sump.svy"
end
`)},
	"shared/sump.svy": {Data: []byte("s1 sump 5 - DOWN\n")},
	"loop.svy":        {Data: []byte("include \"loop2.svy\"\n")},
	"loop2.svy":       {Data: []byte("a b 1 0 0\ninclude loop.svy\n")},
	"open.svy":        {Data: []byte("include half.svy\nend\n")},
	"half.svy":        {Data: []byte("survey s\n a b 1 0 0\n")},
	"climb.svy":       {Data: []byte("include ../outside.svy\n")},
	"bad.svy":         {Data: []byte("include part.svy\n")},
	"part.svy":        {Data: []byte("a b 1 x 0\n")},
	"missing.svy":     {Data: []byte("\n\ninclude nothere.svy\n")},
	"two.svy":         {Data: []byte("include a.svy b.svy\n")},
	"settings.svy":    {Data: []byte("include units.svy\na b 10 0 0\n")},
	"units.svy":       {Data: []byte("units tape feet\n")},
}

func TestIncludeFollowsFiles(t *testing.T) {
	root, err := svy.ParseFile(cave, "cave.svy")
	if err != nil {
		t.Fatal(err)
	}
	legs := root.AllLegs()
	if len(legs) != 3 {
		t.Fatalf("%d legs", len(legs))
	}
	got := []string{legs[0].From + ">" + legs[0].To, legs[1].From + ">" + legs[1].To, legs[2].From + ">" + legs[2].To}
	if strings.Join(got, " ") != "upper.e0>upper.1 upper.1>upper.stream.s1 upper.stream.s1>upper.stream.sump" {
		t.Errorf("legs %v", got)
	}
	if legs[0].Pos.File != "upper/entrance.svy" || legs[2].Pos.File != "shared/sump.svy" || legs[2].Pos.Line != 1 {
		t.Errorf("positions %v %v", legs[0].Pos, legs[2].Pos)
	}
	// units set in an included file carry on, as if written in place
	root, err = svy.ParseFile(cave, "settings.svy")
	if err != nil || root.Legs[0].Fore.Tape != 3.048 {
		t.Errorf("settings from an include: %v %v", err, root.Legs)
	}
}

func TestIncludeProblems(t *testing.T) {
	cases := []struct{ file, want string }{
		{"loop.svy", "loop2.svy:2:9: loop.svy includes itself, by way of loop.svy then loop2.svy"},
		{"open.svy", "half.svy:1:1: survey s is not ended before the end of half.svy"},
		{"climb.svy", "climb.svy:1:9: ../outside.svy is outside the folder"},
		{"bad.svy", "part.svy:1:7"},
		{"missing.svy", "missing.svy:3:9: cannot read nothere.svy"},
		{"two.svy", "two.svy:1:1: include takes one file name"},
	}
	for _, c := range cases {
		_, err := svy.ParseFile(cave, c.file)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s gave %v, want %q", c.file, err, c.want)
		}
	}
	if _, err := svy.ParseFile(cave, "absent.svy"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("absent file gave %v", err)
	}
	if _, err := svy.Parse("t.svy", "include x.svy\n"); err == nil || !strings.Contains(err.Error(), "not read from a file") {
		t.Errorf("text with an include gave %v", err)
	}
	root, err := svy.ParseWith(cave, "inline.svy", "include units.svy\na b 10 0 0\n")
	if err != nil || root.Legs[0].Fore.Tape != 3.048 {
		t.Errorf("ParseWith gave %v", err)
	}
}

func mapFS(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for k, v := range files {
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}
