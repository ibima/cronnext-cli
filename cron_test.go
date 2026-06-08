package main

import (
	"testing"
	"time"
)

func mustParse(t *testing.T, expr string) *Schedule {
	t.Helper()
	s, err := Parse(expr)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expr, err)
	}
	return s
}

func TestParseRejects(t *testing.T) {
	cases := []string{
		"",
		"* * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * * 13 *",
		"* * * * 8",
		"*/0 * * * *",
	}
	for _, expr := range cases {
		if _, err := Parse(expr); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", expr)
		}
	}
}

func TestNextQuarterHours(t *testing.T) {
	s := mustParse(t, "0,15,30,45 * * * *")
	start := time.Date(2024, 3, 4, 10, 7, 0, 0, time.UTC)
	want := []string{"10:15", "10:30", "10:45", "11:00"}
	next := s.Next(start)
	for _, w := range want {
		if got := next.Format("15:04"); got != w {
			t.Fatalf("next = %s, want %s", got, w)
		}
		next = s.Next(next)
	}
}

func TestMondayMorning(t *testing.T) {
	s := mustParse(t, "0 9 * * 1")
	start := time.Date(2024, 3, 5, 12, 0, 0, 0, time.UTC)
	next := s.Next(start)
	if next.Weekday() != time.Monday || next.Hour() != 9 {
		t.Fatalf("got %v", next)
	}
	if next.Format("2006-01-02") != "2024-03-11" {
		t.Fatalf("got date %s", next.Format("2006-01-02"))
	}
}

func TestDayOrWeekday(t *testing.T) {
	s := mustParse(t, "0 0 1 * 1")
	start := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC).Add(time.Minute)
	next := s.Next(start)
	if next.Format("2006-01-02") != "2024-03-04" {
		t.Fatalf("got %s", next.Format("2006-01-02"))
	}
}

func TestStepRange(t *testing.T) {
	s := mustParse(t, "*/20 * * * *")
	start := time.Date(2024, 1, 1, 0, 1, 0, 0, time.UTC)
	next := s.Next(start)
	if next.Format("15:04") != "00:20" {
		t.Fatalf("got %s", next.Format("15:04"))
	}
}
