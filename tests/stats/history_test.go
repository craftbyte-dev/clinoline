package stats_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/clinoline/network"
	"github.com/craftbyte-dev/clinoline/stats"
	"github.com/craftbyte-dev/clinoline/svy"
)

const trips = `
survey entrance
  date 2024-08-10
  team "A. Rees" tape
  team "M. Kerr" book
  a b 10 0 0
  b c 20 90 0
  b - 3 0 0
end
survey streamway
  date 2025-02-14 2025-02-15
  team "M. Kerr" instruments
  team Wyn
  /entrance.c 1 30 0 0
  flags duplicate
  1 2 5 0 0
  survey inlet
    date 2025-03-01
    team Wyn
    flags none
    x y 7 0 0
  end
end
survey old
  p q 4 0 0
end
`

func record(t *testing.T, src string) stats.History {
	t.Helper()
	root, err := svy.Parse("t.svy", src)
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.Build(root)
	if err != nil {
		t.Fatal(err)
	}
	return stats.Record(root, n)
}

func TestTrips(t *testing.T) {
	h := record(t, trips)
	if len(h.Trips) != 4 {
		t.Fatalf("trips %+v", h.Trips)
	}
	want := []struct {
		name   string
		length float64
		legs   int
	}{{"entrance", 30, 2}, {"streamway", 30, 1}, {"streamway.inlet", 7, 1}, {"old", 4, 1}}
	for i, w := range want {
		tr := h.Trips[i]
		if tr.Name != w.name || math.Abs(tr.Length-w.length) > 1e-9 || tr.Legs != w.legs {
			t.Errorf("trip %d is %+v, want %+v", i, tr, w)
		}
	}
	if h.Trips[1].Date.String() != "2025-02-14 to 2025-02-15" || len(h.Trips[1].Team) != 2 {
		t.Errorf("streamway %+v", h.Trips[1])
	}
}

func TestTalliesByYearAndPerson(t *testing.T) {
	h := record(t, trips)
	years := []stats.Tally{{Key: "2024", Surveys: 1, Length: 30}, {Key: "2025", Surveys: 2, Length: 37}, {Key: "undated", Surveys: 1, Length: 4}}
	if len(h.ByYear) != len(years) {
		t.Fatalf("years %+v", h.ByYear)
	}
	for i, w := range years {
		if h.ByYear[i] != w {
			t.Errorf("year %d is %+v, want %+v", i, h.ByYear[i], w)
		}
	}
	people := []stats.Tally{{Key: "M. Kerr", Surveys: 2, Length: 60}, {Key: "Wyn", Surveys: 2, Length: 37}, {Key: "A. Rees", Surveys: 1, Length: 30}}
	if len(h.ByPerson) != len(people) {
		t.Fatalf("people %+v", h.ByPerson)
	}
	for i, w := range people {
		if h.ByPerson[i] != w {
			t.Errorf("person %d is %+v, want %+v", i, h.ByPerson[i], w)
		}
	}
}

func TestTopLevelLegsAndTies(t *testing.T) {
	h := record(t, "team Bo\nteam Al\na b 5 0 0\n")
	if len(h.Trips) != 1 || h.Trips[0].Name != "(top level)" {
		t.Errorf("trips %+v", h.Trips)
	}
	if h.ByPerson[0].Key != "Al" || h.ByPerson[1].Key != "Bo" {
		t.Errorf("a tie is not broken by name: %+v", h.ByPerson)
	}
	if h.ByYear[0].Key != "undated" {
		t.Errorf("years %+v", h.ByYear)
	}
	if h := record(t, "fix a 0 0 0\n"); len(h.Trips) != 0 {
		t.Errorf("no legs gave %+v", h.Trips)
	}
}
