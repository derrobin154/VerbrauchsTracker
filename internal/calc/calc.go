// Package calc turns meter readings into consumption figures.
package calc

import (
	"math"
	"time"
)

// Reading is one meter reading. Date is midnight UTC of the calendar day.
type Reading struct {
	Date  time.Time
	Value float64
	// NewStart is set when the meter was exchanged on Date. Value is then the
	// final reading of the old meter and NewStart the first of the new one.
	NewStart *float64
}

// Base is the value that the next reading is compared with.
func (r Reading) Base() float64 {
	if r.NewStart != nil {
		return *r.NewStart
	}
	return r.Value
}

// Period is the consumption between two consecutive readings.
type Period struct {
	From        time.Time
	To          time.Time
	Days        int
	Consumption float64
	PerDay      float64
	// Changes against the preceding period, nil if there is none. The
	// percentages are also nil if the preceding consumption was not positive.
	Change       *float64
	ChangePct    *float64
	PerDayChange *float64 // percent
}

// Periods returns one entry for every reading after the first. The readings
// must be sorted by date with no duplicates.
func Periods(readings []Reading) []Period {
	if len(readings) < 2 {
		return nil
	}
	out := make([]Period, 0, len(readings)-1)
	for i := 1; i < len(readings); i++ {
		prev, cur := readings[i-1], readings[i]
		p := Period{
			From:        prev.Date,
			To:          cur.Date,
			Days:        days(prev.Date, cur.Date),
			Consumption: Round(cur.Value - prev.Base()),
		}
		p.PerDay = Round(p.Consumption / float64(p.Days))
		if i > 1 {
			last := out[i-2]
			change := Round(p.Consumption - last.Consumption)
			p.Change = &change
			p.ChangePct = pct(p.Consumption, last.Consumption)
			p.PerDayChange = pct(p.Consumption/float64(p.Days), last.Consumption/float64(last.Days))
		}
		out = append(out, p)
	}
	return out
}

// yearTolerance is the number of days that may lack data in a year that still
// counts as complete. People rarely read the meter exactly at New Year.
const yearTolerance = 7

// Year is the consumption within one calendar year.
type Year struct {
	Year        int
	Consumption float64
	PerDay      float64
	DaysCovered int
	Complete    bool
	// Changes against the previous year, only if both years are complete.
	Change    *float64
	ChangePct *float64
}

// Years splits the consumption by calendar year, oldest first. A period that
// spans New Year is divided in proportion to its days on either side.
func Years(readings []Reading) []Year {
	var out []Year
	for _, p := range Periods(readings) {
		for y := p.From.Year(); y <= p.To.Year(); y++ {
			from, to := latest(p.From, newYear(y)), earliest(p.To, newYear(y+1))
			n := days(from, to)
			if n <= 0 {
				continue
			}
			if len(out) == 0 || out[len(out)-1].Year != y {
				out = append(out, Year{Year: y})
			}
			cur := &out[len(out)-1]
			cur.DaysCovered += n
			cur.Consumption += p.Consumption * float64(n) / float64(p.Days)
		}
	}
	for i := range out {
		y := &out[i]
		y.PerDay = Round(y.Consumption / float64(y.DaysCovered))
		y.Consumption = Round(y.Consumption)
		y.Complete = days(newYear(y.Year), newYear(y.Year+1))-y.DaysCovered <= yearTolerance
		if i > 0 && y.Complete && out[i-1].Complete {
			change := Round(y.Consumption - out[i-1].Consumption)
			y.Change = &change
			y.ChangePct = pct(y.Consumption, out[i-1].Consumption)
		}
	}
	return out
}

// NextDue returns the day on which the next reading is expected.
func NextDue(last time.Time, interval string) time.Time {
	switch interval {
	case "weekly":
		return last.AddDate(0, 0, 7)
	case "quarterly":
		return addMonths(last, 3)
	case "yearly":
		return addMonths(last, 12)
	default:
		return addMonths(last, 1)
	}
}

// addMonths keeps the result in the target month, so January 31 plus one month
// is the last day of February.
func addMonths(d time.Time, n int) time.Time {
	first := time.Date(d.Year(), d.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d.Day(), last)-1)
}

// Round limits a figure to the four decimals that the database stores.
func Round(v float64) float64 {
	r := math.Round(v*1e4) / 1e4
	if r == 0 {
		return 0 // avoid negative zero
	}
	return r
}

func pct(cur, prev float64) *float64 {
	if prev <= 0 {
		return nil
	}
	v := math.Round((cur-prev)/prev*1000) / 10
	if v == 0 {
		v = 0
	}
	return &v
}

func days(a, b time.Time) int { return int(math.Round(b.Sub(a).Hours() / 24)) }

func newYear(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }

func latest(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func earliest(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
