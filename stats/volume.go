package stats

import (
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/passage"
	"github.com/craftbyte-dev/clinoline/svy"
)

// Volume is an estimate of the space the survey passes through.
type Volume struct {
	// Cubic metres, from the legs with a full cross section at both ends.
	Total float64
	// Legs counts the legs measured, and Length their length, so the
	// estimate can be judged against the surveyed length.
	Legs   int
	Length float64
	// Biggest is the leg passing through the most space, or -1.
	Biggest int
}

// Estimate takes each leg of passage with all four walls measured at both
// ends and treats it as a frustum of elliptical section: the mean of the
// two end areas times its length. Splays, duplicates and surface legs are
// left out, as they are from the surveyed length.
func Estimate(n *network.Network, walls map[int]svy.Walls) Volume {
	v := Volume{Biggest: -1}
	most := 0.0
	for i, l := range n.Legs {
		if !counted(l.Flags()) {
			continue
		}
		a, okA := walls[l.From]
		b, okB := walls[l.To]
		if !okA || !okB {
			continue
		}
		ea, eb := passage.Area(a), passage.Area(b)
		if ea == 0 || eb == 0 {
			continue
		}
		length := l.Vector.Len()
		cubic := (ea + eb) / 2 * length
		v.Total += cubic
		v.Legs++
		v.Length += length
		if cubic > most {
			most, v.Biggest = cubic, i
		}
	}
	return v
}
