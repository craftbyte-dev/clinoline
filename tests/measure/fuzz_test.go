package measure_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/measure"
)

func FuzzParseLength(f *testing.F) {
	for _, seed := range []string{"12.40", "40ft", "12'6\"", "0'3.5", "999.9", "-1", "1e3", "12'", "'", ".5m", ""} {
		f.Add(seed, 1)
	}
	f.Fuzz(func(t *testing.T, text string, unit int) {
		u := measure.LengthUnit(((unit % 3) + 3) % 3)
		m, err := measure.ParseLength(text, u)
		if err != nil {
			return
		}
		if m < 0 || m > measure.MaxLength || math.IsNaN(m) {
			t.Fatalf("ParseLength(%q, %v) = %v", text, u, m)
		}
		back, err := measure.ParseLength(measure.FormatLength(m, measure.Metres, 6)+"m", measure.Feet)
		if err != nil || math.Abs(back-m) > 1e-6 {
			t.Fatalf("%q read as %v did not survive being written: %v, %v", text, m, back, err)
		}
	})
}

func FuzzParseBearing(f *testing.F) {
	for _, seed := range []string{"041.5", "N41.5E", "S10W", "41:30", "400", "6399", "360", "N90W", "S0E", ""} {
		f.Add(seed, 0)
	}
	f.Fuzz(func(t *testing.T, text string, unit int) {
		u := measure.AngleUnit(((unit % 4) + 4) % 4)
		b, err := measure.ParseBearing(text, u)
		if err != nil {
			return
		}
		if !(b >= 0 && b < 360) {
			t.Fatalf("ParseBearing(%q, %v) = %v", text, u, b)
		}
	})
}

func FuzzParseClino(f *testing.F) {
	for _, seed := range []string{"-05.0", "UP", "d", "level", "100", "-90", "+12", ""} {
		f.Add(seed, 0)
	}
	f.Fuzz(func(t *testing.T, text string, unit int) {
		u := measure.AngleUnit(((unit % 4) + 4) % 4)
		c, err := measure.ParseClino(text, u)
		if err != nil {
			return
		}
		if !(c.Degrees >= -90 && c.Degrees <= 90) {
			t.Fatalf("ParseClino(%q, %v) = %+v", text, u, c)
		}
		if r := c.Reverse().Reverse(); r != c && !(r.Degrees == 0 && c.Degrees == 0) {
			t.Fatalf("%+v reversed twice is %+v", c, r)
		}
	})
}
