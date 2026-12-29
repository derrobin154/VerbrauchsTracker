package calc

import (
	"slices"
	"sort"
	"time"
)

// LastYear returns the consumption in the same calendar days one year before
// period i, or nil if the readings do not tell. Periods that only partly fall
// into these days count in proportion.
func LastYear(periods []Period, i int) *float64 {
	p := periods[i]
	from, to := addMonths(p.From, -12), addMonths(p.To, -12)
	n := days(from, to)
	if n <= 0 {
		return nil
	}
	covered, sum := 0, 0.0
	first := sort.Search(i, func(j int) bool { return periods[j].To.After(from) })
	for _, q := range periods[first:i] {
		overlap := days(latest(from, q.From), earliest(to, q.To))
		if overlap <= 0 {
			break
		}
		// The average of a much longer period says nothing about, for example,
		// a single month of heating.
		if q.Days > 2*p.Days+7 {
			return nil
		}
		covered += overlap
		sum += q.Consumption * float64(overlap) / float64(q.Days)
	}
	// People do not read on the same day each year, so a few days may lack.
	if covered == 0 || n-covered > n/20 {
		return nil
	}
	v := Round(sum / float64(covered) * float64(n))
	return &v
}

const (
	usualPeriods = 12 // how many preceding periods count as usual
	usualMinimum = 3  // how many of them are needed
	usualDays    = 5  // shorter periods vary too much for a judgement
)

// Usual estimates what consumption would be normal for period i, or nil if
// there is too little data. It takes the higher of the same time last year and
// the median of the preceding periods, so that a holiday last year does not
// make this year look high. Without last year it takes the highest of the
// preceding periods instead, because an electric heater, for example, makes
// the median useless in winter. For seasonal meters only last year counts, as
// heating in November always needs more than in October.
func Usual(periods []Period, i int, seasonal bool) *float64 {
	p := periods[i]
	if p.Days < usualDays {
		return nil
	}
	best := 0.0
	last := LastYear(periods, i)
	if last != nil {
		best = *last
	}
	if !seasonal {
		var rates []float64
		for _, q := range periods[max(0, i-usualPeriods):i] {
			if q.Days >= usualDays {
				rates = append(rates, q.Consumption/float64(q.Days))
			}
		}
		if len(rates) >= usualMinimum {
			slices.Sort(rates)
			rate := rates[len(rates)-1]
			if last != nil {
				rate = (rates[(len(rates)-1)/2] + rates[len(rates)/2]) / 2
			}
			best = max(best, Round(rate*float64(p.Days)))
		}
	}
	if best <= 0 {
		return nil
	}
	return &best
}

// High reports whether consumption is more than pct percent above usual.
// A pct of 0 turns the judgement off.
func High(consumption float64, usual *float64, pct int) bool {
	return pct > 0 && usual != nil && consumption > *usual*(1+float64(pct)/100)
}

// Insert returns sorted readings with one more, replacing none. It returns nil
// if the day is already taken.
func Insert(readings []Reading, r Reading) []Reading {
	i, taken := slices.BinarySearchFunc(readings, r.Date, func(a Reading, d time.Time) int { return a.Date.Compare(d) })
	if taken {
		return nil
	}
	return slices.Insert(slices.Clone(readings), i, r)
}

// PercentChange compares with an earlier figure, nil if that is not positive.
func PercentChange(cur, prev float64) *float64 { return pct(cur, prev) }
