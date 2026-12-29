package calc

import (
	"testing"
	"time"
)

// monthly makes readings on the first of each month from the consumption.
func monthly(start string, use ...float64) []Reading {
	d, sum := day(start), 0.0
	out := []Reading{{Date: d}}
	for _, v := range use {
		sum += v
		d = d.AddDate(0, 1, 0)
		out = append(out, Reading{Date: d, Value: sum})
	}
	return out
}

func TestLastYear(t *testing.T) {
	p := Periods(monthly("2025-01-01", 310, 280, 200, 150, 90, 40, 30, 30, 60, 120, 210, 300, 250))
	last := len(p) - 1
	if got := LastYear(p, last); !same(got, ptr(310)) {
		t.Errorf("January against January: %v", got)
	}
	if got := LastYear(p, last-1); got != nil {
		t.Errorf("no data for the year before: %v", *got)
	}

	// Read five days later: the days are taken from both months in proportion.
	r := monthly("2025-01-01", 310, 280)
	r = append(r, Reading{Date: day("2026-01-06"), Value: 3000}, Reading{Date: day("2026-02-06"), Value: 3100})
	p = Periods(r)
	if got := LastYear(p, len(p)-1); !same(got, ptr(260+50)) {
		t.Errorf("shifted days: %v", got)
	}

	// A whole year in one reading says nothing about one month of it.
	p = Periods([]Reading{{Date: day("2025-01-01")}, {Date: day("2026-01-01"), Value: 1000}, {Date: day("2026-02-01"), Value: 1200}})
	if got := LastYear(p, 1); got != nil {
		t.Errorf("month against a year: %v", *got)
	}

	// Yearly readings may drift by some days.
	p = Periods([]Reading{{Date: day("2024-01-01")}, {Date: day("2024-12-30"), Value: 364}, {Date: day("2026-01-04"), Value: 900}})
	if got := LastYear(p, 1); got == nil {
		t.Error("yearly readings must be comparable")
	}

	// February 29 has no counterpart.
	p = Periods([]Reading{{Date: day("2027-02-28")}, {Date: day("2028-02-28"), Value: 5}, {Date: day("2028-02-29"), Value: 6}})
	if got := LastYear(p, 1); got != nil {
		t.Errorf("leap day: %v", *got)
	}
}

func TestUsual(t *testing.T) {
	check := func(name string, readings []Reading, seasonal bool, want *float64) {
		t.Helper()
		p := Periods(readings)
		if got := Usual(p, len(p)-1, seasonal); !same(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
	// 31, 28 and 31 days with 1 per day, then April with 30.
	steady := monthly("2026-01-01", 31, 28, 31, 90)
	check("preceding periods", steady, false, ptr(30))
	check("seasonal without last year", steady, true, nil)
	check("heat pump in its first year", monthly("2026-01-01", 620, 280, 155, 60, 31, 60), false, ptr(600))
	check("too little data", steady[:4], false, nil)

	year := monthly("2025-01-01", 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31, 62)
	check("both agree", year, false, ptr(31))
	winter := monthly("2025-01-01", 310, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31, 320)
	check("last year is higher", winter, false, ptr(310))
	check("seasonal uses last year", winter, true, ptr(310))
	holiday := monthly("2025-01-01", 2, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31, 31)
	check("holiday last year", holiday, false, ptr(31))
	check("only zeros", monthly("2026-01-01", 0, 0, 0, 5), false, nil)
	short := append(monthly("2026-01-01", 31, 28, 31), Reading{Date: day("2026-04-03"), Value: 500})
	check("two days", short, false, nil)
}

func TestHigh(t *testing.T) {
	for _, c := range []struct {
		usual *float64
		pct   int
		want  bool
	}{{ptr(100), 50, true}, {ptr(110), 50, false}, {ptr(1), 0, false}, {nil, 50, false}} {
		if got := High(160, c.usual, c.pct); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestInsert(t *testing.T) {
	r := monthly("2026-01-01", 1, 1)
	if got := Insert(r, Reading{Date: day("2026-01-15"), Value: 0.5}); len(got) != 4 || got[1].Value != 0.5 || len(r) != 3 {
		t.Errorf("got %v", got)
	}
	if Insert(r, Reading{Date: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)}) != nil {
		t.Error("the day is taken")
	}
}
