package calc

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func ptr(v float64) *float64 { return &v }

func same(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func TestPeriods(t *testing.T) {
	got := Periods([]Reading{
		{Date: day("2026-01-01"), Value: 1000},
		{Date: day("2026-02-01"), Value: 1310},
		{Date: day("2026-03-01"), Value: 1590},
	})
	if len(got) != 2 {
		t.Fatalf("got %d periods, want 2", len(got))
	}
	if p := got[0]; p.Consumption != 310 || p.Days != 31 || p.PerDay != 10 || p.Change != nil || p.ChangePct != nil {
		t.Errorf("first period: %+v", p)
	}
	// February used less in total but exactly the same per day.
	if p := got[1]; p.Consumption != 280 || !same(p.Change, ptr(-30)) || !same(p.ChangePct, ptr(-9.7)) || !same(p.PerDayChange, ptr(0)) {
		t.Errorf("second period: %+v", p)
	}
	if Periods([]Reading{{Date: day("2026-01-01")}}) != nil {
		t.Error("a single reading has no period")
	}
}

func TestPeriodsMeterExchange(t *testing.T) {
	got := Periods([]Reading{
		{Date: day("2026-01-01"), Value: 9900},
		{Date: day("2026-01-11"), Value: 9950, NewStart: ptr(3)},
		{Date: day("2026-01-21"), Value: 63},
	})
	if got[0].Consumption != 50 || got[1].Consumption != 60 {
		t.Errorf("got %v and %v, want 50 and 60", got[0].Consumption, got[1].Consumption)
	}
}

func TestPeriodsZeroBefore(t *testing.T) {
	got := Periods([]Reading{
		{Date: day("2026-01-01"), Value: 5},
		{Date: day("2026-01-02"), Value: 5},
		{Date: day("2026-01-03"), Value: 7},
	})
	if got[1].ChangePct != nil || !same(got[1].Change, ptr(2)) {
		t.Errorf("no percentage against zero: %+v", got[1])
	}
}

func TestYears(t *testing.T) {
	got := Years([]Reading{
		{Date: day("2023-12-31"), Value: 0},
		{Date: day("2024-12-31"), Value: 366},
		{Date: day("2025-12-31"), Value: 366 + 730},
		{Date: day("2026-03-01"), Value: 366 + 730 + 60},
	})
	if len(got) != 4 {
		t.Fatalf("got %d years, want 4: %+v", len(got), got)
	}
	if y := got[0]; y.Year != 2023 || y.DaysCovered != 1 || y.Complete {
		t.Errorf("2023: %+v", y)
	}
	if y := got[1]; y.Year != 2024 || y.Consumption != 367 || !y.Complete || y.Change != nil {
		t.Errorf("2024: %+v", y)
	}
	if y := got[2]; !y.Complete || y.DaysCovered != 365 || y.Consumption != 729 || !same(y.Change, ptr(362)) {
		t.Errorf("2025: %+v", y)
	}
	if y := got[3]; y.Complete || y.Change != nil {
		t.Errorf("2026: %+v", y)
	}
}

func TestYearReadOnLastDayIsComplete(t *testing.T) {
	got := Years([]Reading{
		{Date: day("2025-01-02"), Value: 0},
		{Date: day("2025-12-31"), Value: 1000},
	})
	if len(got) != 1 || !got[0].Complete || got[0].Consumption != 1000 {
		t.Errorf("got %+v", got)
	}
}

func TestNextDue(t *testing.T) {
	for _, c := range []struct{ last, interval, want string }{
		{"2026-01-31", "weekly", "2026-02-07"},
		{"2026-01-31", "monthly", "2026-02-28"},
		{"2026-11-30", "quarterly", "2027-02-28"},
		{"2024-02-29", "yearly", "2025-02-28"},
		{"2026-12-15", "monthly", "2027-01-15"},
	} {
		if got := NextDue(day(c.last), c.interval).Format(time.DateOnly); got != c.want {
			t.Errorf("%s %s: got %s, want %s", c.last, c.interval, got, c.want)
		}
	}
}
