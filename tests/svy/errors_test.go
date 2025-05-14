package svy_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/svy"
)

func TestEveryProblemIsReported(t *testing.T) {
	_, err := svy.Parse("t.svy", "a b x 0 0\nb c 1 0 0\nc d 1 400 0\nunits tape miles\nd e 1 0 0\n")
	var list svy.ErrorList
	if !errors.As(err, &list) || len(list) != 3 {
		t.Fatalf("got %v", err)
	}
	if lines := [3]int{list[0].Pos.Line, list[1].Pos.Line, list[2].Pos.Line}; lines != [3]int{1, 3, 4} {
		t.Errorf("lines %v", lines)
	}
	msg := err.Error()
	if strings.Count(msg, "\n") != 2 || !strings.HasPrefix(msg, "t.svy:1:5: length") {
		t.Errorf("message\n%s", msg)
	}
	var first *svy.Error
	if !errors.As(err, &first) || first.Pos.Line != 1 {
		t.Errorf("errors.As found %v", first)
	}
}

func TestReadingStopsAfterTooManyProblems(t *testing.T) {
	src := strings.Repeat("a b x 0 0\n", svy.MaxErrors+5) + "survey open\n"
	_, err := svy.Parse("t.svy", src)
	var list svy.ErrorList
	if !errors.As(err, &list) || len(list) != svy.MaxErrors {
		t.Fatalf("got %d problems", len(list))
	}
	if !strings.HasSuffix(err.Error(), "... and reading stopped there") {
		t.Errorf("message ends %q", err.Error()[len(err.Error())-40:])
	}
}

func TestUnendedSurveyIsReportedWithOtherProblems(t *testing.T) {
	_, err := svy.Parse("t.svy", "survey s\n a b x 0 0\n")
	var list svy.ErrorList
	if !errors.As(err, &list) || len(list) != 2 || !strings.Contains(list[1].Msg, "survey s is not ended") {
		t.Errorf("got %v", err)
	}
}

func TestAnIncludeLeftOpenIsClosed(t *testing.T) {
	_, err := svy.ParseFile(cave, "open.svy")
	var list svy.ErrorList
	if !errors.As(err, &list) || len(list) != 2 || !strings.Contains(list[1].Msg, "end with no survey") {
		t.Fatalf("got %v", err)
	}
	// the survey half.svy left open is closed for it, so the end line in
	// open.svy that tried to close it is reported as ending nothing
	if !strings.Contains(list[0].Msg, "not ended before the end of half.svy") {
		t.Errorf("first problem %v", list[0])
	}
}

func TestLexProblemInAnIncludeIsCollected(t *testing.T) {
	fsys := map[string]string{"top.svy": "include bad.svy\na b x 0 0\n", "bad.svy": "team \"open\n"}
	_, err := svy.ParseWith(mapFS(fsys), "top.svy", fsys["top.svy"])
	var list svy.ErrorList
	if !errors.As(err, &list) || len(list) != 2 || list[0].Pos.File != "bad.svy" || list[1].Pos.File != "top.svy" {
		t.Errorf("got %v", err)
	}
}
