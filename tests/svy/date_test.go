package svy_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/clinoline/svy"
)

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestDates(t *testing.T) {
	root := parse(t, `
a b 1 0 0
date 2025-02-14
b c 1 0 0
survey lower
  c d 1 0 0
  date 2025-03-01 2025-03-03
  d e 1 0 0
end
e f 1 0 0
`)
	legs := root.AllLegs()
	if !legs[0].Settings.Date.IsZero() || legs[0].Settings.Date.String() != "undated" {
		t.Errorf("first leg dated %v", legs[0].Settings.Date)
	}
	if got := legs[1].Settings.Date.String(); got != "2025-02-14" {
		t.Errorf("second leg %s", got)
	}
	lower := root.Surveys[0]
	if got := lower.Date.String(); got != "2025-03-01 to 2025-03-03" {
		t.Errorf("lower %s", got)
	}
	if got := legs[3].Settings.Date.String(); got != "2025-02-14" {
		t.Errorf("leg before the inner date line %s", got)
	}
	if got := legs[4].Settings.Date.Mid(); !got.Equal(day("2025-03-02")) {
		t.Errorf("middle of the trip %v", got)
	}
	if got := legs[2].Settings.Date.String(); got != "2025-02-14" {
		t.Errorf("root leg after the survey %s", got)
	}
	if got := root.Date.String(); got != "2025-02-14" {
		t.Errorf("root %s", got)
	}
}

func TestSurveyInheritsItsParentsDate(t *testing.T) {
	root := parse(t, "date 2024-08-10\nsurvey s\n a b 1 0 0\nend\n")
	if got := root.Surveys[0].Date.String(); got != "2024-08-10" {
		t.Errorf("inner survey %s", got)
	}
}

func TestTeam(t *testing.T) {
	root := parse(t, `
survey s
  team "A. Rees" tape book
  team "M. Kerr" Instruments
  team Wyn
end
`)
	team := root.Surveys[0].Team
	if len(team) != 3 {
		t.Fatalf("team %+v", team)
	}
	if team[0].Name != "A. Rees" || strings.Join(team[0].Roles, ",") != "tape,book" {
		t.Errorf("first member %+v", team[0])
	}
	if strings.Join(team[1].Roles, ",") != "instruments" || len(team[2].Roles) != 0 {
		t.Errorf("roles %+v %+v", team[1], team[2])
	}
}

func TestDateAndTeamProblems(t *testing.T) {
	parseErr(t, "date\n", 1, 1, "takes a day")
	parseErr(t, "date 2025-02-30\n", 1, 6, "YYYY-MM-DD")
	parseErr(t, "date 14/02/2025\n", 1, 6, "YYYY-MM-DD")
	parseErr(t, "date 1650-01-01\n", 1, 6, "too early")
	parseErr(t, "date 2025-02-14 2025-02-13\n", 1, 17, "end before it starts")
	parseErr(t, "date 2025-01-01 2025-06-01\n", 1, 17, "60 days")
	parseErr(t, "date 2025-01-01 x\n", 1, 17, "YYYY-MM-DD")
	parseErr(t, "team\n", 1, 1, "takes a name")
	parseErr(t, "team \"  \"\n", 1, 6, "needs a name")
	parseErr(t, "team Wyn\nteam Wyn tape\n", 2, 6, "already on the team")
	parseErr(t, "team Wyn bolting\n", 1, 10, "unknown role")
}

func TestDatesType(t *testing.T) {
	d := svy.Dates{First: day("2025-01-01"), Last: day("2025-01-01")}
	if d.IsZero() || d.String() != "2025-01-01" || !d.Mid().Equal(d.First) {
		t.Errorf("single day %v", d)
	}
}
