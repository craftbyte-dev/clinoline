package svy_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/clinoline/svy"
)

func words(l svy.Line) []string {
	out := make([]string, len(l.Tokens))
	for i, t := range l.Tokens {
		out[i] = t.Text
	}
	return out
}

func TestLexWordsAndComments(t *testing.T) {
	src := "# header comment\n\nsurvey upper  # the upper series\n\tA0 A1\t12.40 041.5 -05.0\nend\n"
	lines, err := svy.Lex("cave.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"survey", "upper"}, {"A0", "A1", "12.40", "041.5", "-05.0"}, {"end"}}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines: %v", len(lines), lines)
	}
	for i, w := range want {
		if got := strings.Join(words(lines[i]), "|"); got != strings.Join(w, "|") {
			t.Errorf("line %d = %q, want %q", i, got, strings.Join(w, "|"))
		}
	}
	if p := lines[1].Pos(); p.Line != 4 || p.Col != 2 || p.File != "cave.svy" {
		t.Errorf("row starts at %v", p)
	}
	if p := lines[1].Tokens[2].Pos; p.Col != 8 {
		t.Errorf("tape starts at column %d", p.Col)
	}
	if lines[0].Keyword() != "survey" {
		t.Errorf("keyword %q", lines[0].Keyword())
	}
}

func TestLexQuotes(t *testing.T) {
	lines, err := svy.Lex("", `team "A. Rees" tape "say \"hi\"" "back\\slash" ""`)
	if err != nil {
		t.Fatal(err)
	}
	got := words(lines[0])
	want := []string{"team", "A. Rees", "tape", `say "hi"`, `back\slash`, ""}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q", got)
	}
	if !lines[0].Tokens[1].Quoted || lines[0].Tokens[2].Quoted {
		t.Error("quoted flags wrong")
	}
	quotedKeyword, _ := svy.Lex("", `"end" now`)
	if quotedKeyword[0].Keyword() != "" {
		t.Errorf("a quoted first word is keyword %q", quotedKeyword[0].Keyword())
	}
}

func TestLexQuoteEndsWord(t *testing.T) {
	lines, err := svy.Lex("", `a"b c"d#e`)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(words(lines[0]), "|"); got != "a|b c|d" {
		t.Errorf("got %q", got)
	}
	lines, _ = svy.Lex("", `"a # not a comment"`)
	if lines[0].Tokens[0].Text != "a # not a comment" {
		t.Errorf("got %q", lines[0].Tokens[0].Text)
	}
}

func TestLexUnclosedQuote(t *testing.T) {
	_, err := svy.Lex("x.svy", "ok line\n  team \"A. Rees\n")
	var e *svy.Error
	if !errors.As(err, &e) {
		t.Fatalf("got %v", err)
	}
	if e.Pos.Line != 2 || e.Pos.Col != 8 || !strings.Contains(e.Msg, "not closed") {
		t.Errorf("got %v", e)
	}
	if got := err.Error(); got != "x.svy:2:8: the quote is not closed" {
		t.Errorf("message %q", got)
	}
}

func TestLexColumnsCountCharacters(t *testing.T) {
	lines, err := svy.Lex("", "\"Ogof Ddû\" é 5")
	if err != nil {
		t.Fatal(err)
	}
	if c := lines[0].Tokens[2].Pos.Col; c != 14 {
		t.Errorf("third word at column %d", c)
	}
}

func TestLexLineEndingsAndMark(t *testing.T) {
	bom := string(rune(0xfeff))
	lines, err := svy.Lex("", bom+"a b\r\nc\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0].Tokens[0].Text != "a" || lines[1].Tokens[0].Text != "c" {
		t.Errorf("got %v", lines)
	}
	if lines[0].Tokens[0].Pos.Col != 1 {
		t.Errorf("the byte order mark moved the first column to %d", lines[0].Tokens[0].Pos.Col)
	}
	if _, err := svy.Lex("bad.svy", "a \xff b"); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Errorf("invalid bytes gave %v", err)
	}
}

func TestPosString(t *testing.T) {
	if got := (svy.Pos{Line: 3, Col: 4}).String(); got != "3:4" {
		t.Errorf("got %q", got)
	}
}
