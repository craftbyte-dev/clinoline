package cli

import (
	"encoding/json"
	"math"
	"sort"

	"github.com/craftbyte-dev/clinoline/geom"
	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

// mm rounds metres to the millimetre for JSON, so files compare cleanly
// from one run to the next.
func mm(v float64) float64 {
	r := math.Round(v*1000) / 1000
	if r == 0 {
		return 0 // no negative zero
	}
	return r
}

type jsonVec struct {
	East  float64 `json:"east"`
	North float64 `json:"north"`
	Up    float64 `json:"up"`
}

func vec(v geom.Vec3) jsonVec { return jsonVec{mm(v.E), mm(v.N), mm(v.Z)} }

type jsonStation struct {
	Name    string   `json:"name"`
	At      jsonVec  `json:"at"`
	Fixed   bool     `json:"fixed,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
}

func (e *env) writeJSON(v any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func stationsJSON(n *network.Network, at []geom.Vec3, splays bool) []jsonStation {
	out := []jsonStation{}
	for i, s := range n.Stations {
		if svy.Anonymous(s.Name) && !splays {
			continue
		}
		out = append(out, jsonStation{Name: s.Name, At: vec(at[i]), Fixed: s.Fixed, Aliases: s.Aliases})
	}
	return out
}

type jsonLoop struct {
	Legs       int      `json:"legs"`
	Length     float64  `json:"length"`
	Misclosure jsonVec  `json:"misclosure"`
	Misses     float64  `json:"misses"`
	Percent    float64  `json:"percent"`
	Fixes      bool     `json:"between_fixes,omitempty"`
	Stations   []string `json:"stations"`
}

func loopsJSON(n *network.Network, loops []network.Loop) []jsonLoop {
	out := []jsonLoop{}
	for _, l := range loops {
		var names []string
		for _, i := range n.LoopStations(l) {
			names = append(names, n.Stations[i].Name)
		}
		out = append(out, jsonLoop{
			Legs: len(l.Steps), Length: mm(l.Length), Misclosure: vec(l.Misclosure),
			Misses: mm(l.Misclosure.Len()), Percent: math.Round(l.Error()*100) / 100,
			Fixes: l.Closing == -1, Stations: names,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Percent > out[j].Percent })
	return out
}

type jsonStats struct {
	Length     float64 `json:"length"`
	Horizontal float64 `json:"horizontal"`
	Duplicate  float64 `json:"duplicate"`
	Surface    float64 `json:"surface"`
	Splay      float64 `json:"splay"`
	Legs       int     `json:"legs"`
	Splays     int     `json:"splays"`
	Stations   int     `json:"stations"`
	Fixes      int     `json:"fixes"`
	Loops      int     `json:"loops"`
	Depth      float64 `json:"depth"`
	Extent     float64 `json:"extent"`
	Highest    string  `json:"highest,omitempty"`
	Lowest     string  `json:"lowest,omitempty"`
	Volume     float64 `json:"volume"`
	VolumeLegs int     `json:"volume_legs"`
}

func statsJSON(n *network.Network, s stats.Summary) jsonStats {
	j := jsonStats{
		Length: mm(s.Length), Horizontal: mm(s.Horizontal), Duplicate: mm(s.Duplicate), Surface: mm(s.Surface),
		Splay: mm(s.Splay), Legs: s.Legs, Splays: s.Splays, Stations: s.Stations, Fixes: s.Fixes, Loops: s.Loops,
		Depth: mm(s.Depth), Extent: mm(s.Extent),
	}
	if s.Highest >= 0 {
		j.Highest, j.Lowest = n.Stations[s.Highest].Name, n.Stations[s.Lowest].Name
	}
	return j
}
