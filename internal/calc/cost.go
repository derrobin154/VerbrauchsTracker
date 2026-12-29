package calc

import (
	"math"
	"time"
)

// Tariff is what a meter costs, in euros.
type Tariff struct {
	UnitPrice float64
	BaseFee   float64 // per month
	Payment   float64 // one advance payment
	Payments  int     // advance payments per billing year
	Start     time.Time
}

// Cost is the price of a consumption, including the base fee for its days.
func (t Tariff) Cost(consumption float64, days int) float64 {
	return cents(consumption*t.UnitPrice + t.BaseFee*12/365*float64(days))
}

// Forecast compares the expected cost of a billing year with its payments.
type Forecast struct {
	From time.Time
	To   time.Time // last day
	// Until is the last reading within the year, zero if there is none yet.
	Until       time.Time
	Consumption float64
	Cost        float64
	CostSoFar   float64
	Paid        float64 // all payments of the year
	// Difference is positive if money has to be paid on top.
	Difference float64
	// Suggested is the payment that would cover the cost, in full euros.
	Suggested float64
	// LastYear tells that the open days follow the same days one year before,
	// rather than the average.
	LastYear bool
}

// NewForecast looks at the billing year that contains today. It returns nil if
// there is no consumption yet.
func NewForecast(readings []Reading, t Tariff, today time.Time) *Forecast {
	periods := Periods(readings)
	if len(periods) == 0 {
		return nil
	}
	years := today.Year() - t.Start.Year()
	from := addMonths(t.Start, 12*years)
	if from.After(today) {
		years--
		from = addMonths(t.Start, 12*years)
	}
	end := addMonths(t.Start, 12*(years+1))
	first, last := periods[0].From, periods[len(periods)-1].To

	known, knownDays := within(periods, from, end)
	recent, recentDays := within(periods, last.AddDate(0, 0, -365), last)
	average := recent / float64(recentDays)

	// The heating season makes gas and heat uneven over the year, so the same
	// days one year before beat the average. They must be covered completely.
	open := latest(last, from)
	openDays := days(open, end)
	expected := average * float64(openDays)
	before, beforeDays := within(periods, open.AddDate(-1, 0, 0), end.AddDate(-1, 0, 0))
	lastYear := beforeDays > 0 && beforeDays == days(open.AddDate(-1, 0, 0), end.AddDate(-1, 0, 0))
	if lastYear {
		expected = before / float64(beforeDays) * float64(openDays)
	}
	if first.After(from) { // the year began before the first reading
		expected += average * float64(days(from, first))
	}

	f := &Forecast{From: from, To: end.AddDate(0, 0, -1), LastYear: lastYear, Consumption: Round(known + expected)}
	if knownDays > 0 {
		f.Until = last
		f.CostSoFar = t.Cost(known, knownDays)
	}
	f.Cost = cents(f.Consumption*t.UnitPrice + t.BaseFee*12)
	f.Paid = cents(t.Payment * float64(t.Payments))
	f.Difference = cents(f.Cost - f.Paid)
	f.Suggested = math.Max(0, math.Ceil(f.Cost/float64(t.Payments)))
	return f
}

// within adds up the consumption between two days and the days with data. A
// period that reaches beyond them counts in proportion to its days.
func within(periods []Period, from, to time.Time) (consumption float64, covered int) {
	for _, p := range periods {
		if n := days(latest(p.From, from), earliest(p.To, to)); n > 0 {
			consumption += p.Consumption * float64(n) / float64(p.Days)
			covered += n
		}
	}
	return consumption, covered
}

func cents(v float64) float64 {
	r := math.Round(v*100) / 100
	if r == 0 {
		return 0 // avoid negative zero
	}
	return r
}
