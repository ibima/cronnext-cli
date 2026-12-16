package main

import (
	"testing"
	"time"
)

func TestSteppedMinutes(t *testing.T) {
	s, err := Parse("*/20 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 1, 1, 0, 1, 0, 0, time.UTC)
	next := s.Next(start)
	if got := next.Format("15:04"); got != "00:20" {
		t.Fatalf("got %s", got)
	}
}
