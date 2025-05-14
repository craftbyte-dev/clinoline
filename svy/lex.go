// Package svy reads the survey files clinoline works from.
//
// A file is line based. A hash starts a comment that runs to the end of
// the line. Each remaining line is either a directive, whose first word
// is a keyword such as survey, units or fix, or a row of readings in the
// order the current data directive sets. Words are split on spaces and
// tabs, and a word in double quotes may hold spaces.
package svy

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Pos is a place in a file. Line and Col count from 1, and Col counts
// characters rather than bytes so it matches what an editor shows.
type Pos struct {
	File string
	Line int
	Col  int
}

func (p Pos) String() string {
	if p.File == "" {
		return fmt.Sprintf("%d:%d", p.Line, p.Col)
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Error is a problem in a survey file, tied to where it was found.
type Error struct {
	Pos Pos
	Msg string
}

func (e *Error) Error() string { return e.Pos.String() + ": " + e.Msg }

// ErrorList is every problem found in a file, in the order met.
type ErrorList []*Error

func (l ErrorList) Error() string {
	var b strings.Builder
	for i, e := range l {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(e.Error())
	}
	if len(l) >= MaxErrors {
		b.WriteString("\n... and reading stopped there")
	}
	return b.String()
}

// Unwrap gives the problems to errors.Is and errors.As.
func (l ErrorList) Unwrap() []error {
	out := make([]error, len(l))
	for i, e := range l {
		out[i] = e
	}
	return out
}

func errorf(p Pos, format string, args ...any) *Error {
	return &Error{Pos: p, Msg: fmt.Sprintf(format, args...)}
}

// Token is one word of a line.
type Token struct {
	Text string
	Pos  Pos
	// Quoted is set when the word was written in double quotes, which
	// keeps a quoted "end" from being read as a keyword.
	Quoted bool
}

// Line is the words of one line that had any.
type Line struct {
	Tokens []Token
}

// Pos is where the line's first word starts.
func (l Line) Pos() Pos { return l.Tokens[0].Pos }

// Keyword is the lower cased first word, or "" when it was quoted.
func (l Line) Keyword() string {
	if l.Tokens[0].Quoted {
		return ""
	}
	return strings.ToLower(l.Tokens[0].Text)
}

// Lex splits a file into lines of words, dropping comments and blank
// lines. Inside quotes a backslash escapes a quote or another backslash.
func Lex(file, text string) ([]Line, error) {
	if !utf8.ValidString(text) {
		return nil, errorf(Pos{File: file, Line: 1, Col: 1}, "the file is not UTF-8 text")
	}
	text = strings.TrimPrefix(text, "\uFEFF")
	var out []Line
	for i, raw := range strings.Split(text, "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		toks, err := lexLine(file, i+1, raw)
		if err != nil {
			return nil, err
		}
		if len(toks) > 0 {
			out = append(out, Line{Tokens: toks})
		}
	}
	return out, nil
}

func lexLine(file string, n int, raw string) ([]Token, error) {
	var toks []Token
	rs := []rune(raw)
	for i := 0; i < len(rs); {
		r := rs[i]
		switch {
		case r == ' ' || r == '\t':
			i++
		case r == '#':
			return toks, nil
		case r == '"':
			start := Pos{File: file, Line: n, Col: i + 1}
			var b strings.Builder
			i++
			closed := false
			for i < len(rs) {
				c := rs[i]
				if c == '\\' && i+1 < len(rs) && (rs[i+1] == '"' || rs[i+1] == '\\') {
					b.WriteRune(rs[i+1])
					i += 2
					continue
				}
				i++
				if c == '"' {
					closed = true
					break
				}
				b.WriteRune(c)
			}
			if !closed {
				return nil, errorf(start, "the quote is not closed")
			}
			toks = append(toks, Token{Text: b.String(), Pos: start, Quoted: true})
		default:
			start := i
			for i < len(rs) && rs[i] != ' ' && rs[i] != '\t' && rs[i] != '#' && rs[i] != '"' {
				i++
			}
			toks = append(toks, Token{Text: string(rs[start:i]), Pos: Pos{File: file, Line: n, Col: start + 1}})
		}
	}
	return toks, nil
}
