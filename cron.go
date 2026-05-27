package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Schedule is a parsed five-field cron expression.
type Schedule struct {
	minute   [60]bool
	hour     [24]bool
	day      [32]bool
	month    [13]bool
	weekday  [7]bool
	dayStar  bool
	weekStar bool
}

// Parse reads a standard five-field cron expression.
func Parse(expr string) (*Schedule, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}
	s := &Schedule{}

	minute, _, err := parseField(fields[0], 0, 59)
	if err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	for v := range minute {
		s.minute[v] = true
	}

	hour, _, err := parseField(fields[1], 0, 23)
	if err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	for v := range hour {
		s.hour[v] = true
	}

	day, dayStar, err := parseField(fields[2], 1, 31)
	if err != nil {
		return nil, fmt.Errorf("day: %w", err)
	}
	for v := range day {
		s.day[v] = true
	}
	s.dayStar = dayStar

	month, _, err := parseField(fields[3], 1, 12)
	if err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	for v := range month {
		s.month[v] = true
	}

	weekday, weekStar, err := parseField(fields[4], 0, 7)
	if err != nil {
		return nil, fmt.Errorf("weekday: %w", err)
	}
	for v := range weekday {
		if v == 7 {
			v = 0
		}
		s.weekday[v] = true
	}
	s.weekStar = weekStar

	return s, nil
}

func parseField(spec string, min, max int) (map[int]bool, bool, error) {
	values := make(map[int]bool)
	star := spec == "*"
	for _, part := range strings.Split(spec, ",") {
		if part == "" {
			return nil, false, fmt.Errorf("empty item")
		}
		step := 1
		base := part
		if i := strings.Index(part, "/"); i >= 0 {
			base = part[:i]
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n <= 0 {
				return nil, false, fmt.Errorf("bad step %q", part)
			}
			step = n
		}

		start, end := min, max
		if base != "*" {
			if strings.Contains(base, "-") {
				bounds := strings.Split(base, "-")
				if len(bounds) != 2 {
					return nil, false, fmt.Errorf("bad range %q", base)
				}
				a, err := strconv.Atoi(bounds[0])
				if err != nil {
					return nil, false, fmt.Errorf("bad number %q", bounds[0])
				}
				b, err := strconv.Atoi(bounds[1])
				if err != nil {
					return nil, false, fmt.Errorf("bad number %q", bounds[1])
				}
				start, end = a, b
			} else {
				v, err := strconv.Atoi(base)
				if err != nil {
					return nil, false, fmt.Errorf("bad number %q", base)
				}
				start, end = v, v
				if step > 1 {
					end = max
				}
			}
		}

		if start < min || end > max || start > end {
			return nil, false, fmt.Errorf("value out of range %q", part)
		}
		for v := start; v <= end; v += step {
			values[v] = true
		}
	}
	if len(values) == 0 {
		return nil, false, fmt.Errorf("empty field")
	}
	return values, star, nil
}

// Next returns the first matching time strictly after the given moment.
func (s *Schedule) Next(after time.Time) time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		if !s.month[int(t.Month())] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !s.dayMatches(t) {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !s.hour[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
			continue
		}
		if !s.minute[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	return time.Time{}
}

func (s *Schedule) dayMatches(t time.Time) bool {
	day := s.day[t.Day()]
	weekday := s.weekday[int(t.Weekday())]
	if s.dayStar && s.weekStar {
		return true
	}
	if s.dayStar {
		return weekday
	}
	if s.weekStar {
		return day
	}
	return day || weekday
}
