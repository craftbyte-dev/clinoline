package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/clinoline/geom"
)

// table writes rows with each column padded to its widest cell. Columns
// listed in right are aligned to the right, for numbers.
func table(w io.Writer, rows [][]string, right ...int) {
	var widths []int
	for _, r := range rows {
		for i, c := range r {
			if i >= len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], len([]rune(c)))
		}
	}
	isRight := map[int]bool{}
	for _, i := range right {
		isRight[i] = true
	}
	for _, r := range rows {
		cells := make([]string, len(r))
		for i, c := range r {
			pad := strings.Repeat(" ", widths[i]-len([]rune(c)))
			if isRight[i] {
				cells[i] = pad + c
			} else {
				cells[i] = c + pad
			}
		}
		fmt.Fprintln(w, strings.TrimRight(strings.Join(cells, "  "), " "))
	}
}

// fixed formats a number to the given places, never as a negative zero.
func fixed(v float64, places int) string {
	s := strconv.FormatFloat(v, 'f', places, 64)
	if strings.Trim(s, "-0.") == "" {
		return strings.TrimPrefix(s, "-")
	}
	return s
}

// signed is fixed with a sign always shown, so a column of differences
// lines up: +0.000 rather than -0.000 for something that rounds away.
func signed(v float64, places int) string {
	s := fixed(v, places)
	if !strings.HasPrefix(s, "-") {
		s = "+" + s
	}
	return s
}

func coords(v geom.Vec3) []string {
	return []string{fixed(v.E, 3), fixed(v.N, 3), fixed(v.Z, 3)}
}

func plural(k int, one, many string) string {
	if k == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", k, many)
}
