package calc

import "testing"

func TestCost(t *testing.T) {
	if got := (Tariff{UnitPrice: 0.3245}).Cost(100, 30); got != 32.45 {
		t.Errorf("price only: %v", got)
	}
	if got := (Tariff{UnitPrice: 0.3, BaseFee: 10}).Cost(100, 73); got != 54 {
		t.Errorf("with base fee: %v", got)
	}
}

func TestForecastFollowsLastYear(t *testing.T) {
	// 1000 in the winter half and 100 in the summer half of the year before.
	readings := []Reading{
		{Date: day("2025-01-01"), Value: 0},
		{Date: day("2025-07-01"), Value: 1000},
		{Date: day("2026-01-01"), Value: 1100},
		{Date: day("2026-07-01"), Value: 2000},
	}
	tariff := Tariff{UnitPrice: 1, BaseFee: 10, Payment: 90, Payments: 11, Start: day("2020-01-01")}
	f := NewForecast(readings, tariff, day("2026-07-10"))
	if f == nil || !f.LastYear || f.Consumption != 1000 || f.Cost != 1120 || f.Paid != 990 || f.Difference != 130 || f.Suggested != 102 {
		t.Errorf("got %+v", f)
	}
	if !f.From.Equal(day("2026-01-01")) || !f.To.Equal(day("2026-12-31")) || !f.Until.Equal(day("2026-07-01")) {
		t.Errorf("dates: %+v", f)
	}
	if f.CostSoFar != 959.51 { // 900 and 181 days of base fee
		t.Errorf("so far: %v", f.CostSoFar)
	}
}

func TestForecastAverage(t *testing.T) {
	readings := []Reading{
		{Date: day("2026-03-01"), Value: 0},
		{Date: day("2026-03-11"), Value: 20},
	}
	tariff := Tariff{UnitPrice: 0.5, Payment: 50, Payments: 12, Start: day("2027-02-01")}
	f := NewForecast(readings, tariff, day("2026-03-15"))
	if f == nil || f.LastYear || f.Consumption != 730 || f.Cost != 365 || f.Difference != -235 {
		t.Errorf("got %+v", f)
	}
	if !f.From.Equal(day("2026-02-01")) || !f.To.Equal(day("2027-01-31")) {
		t.Errorf("dates: %+v", f)
	}
	if NewForecast(readings[:1], tariff, day("2026-03-15")) != nil {
		t.Error("no forecast without consumption")
	}
}

func TestForecastWithoutReadingInTheYear(t *testing.T) {
	readings := []Reading{
		{Date: day("2025-11-01"), Value: 0},
		{Date: day("2025-12-01"), Value: 30},
	}
	f := NewForecast(readings, Tariff{UnitPrice: 1, Payments: 12, Start: day("2026-01-01")}, day("2026-01-05"))
	if f == nil || !f.Until.IsZero() || f.CostSoFar != 0 || f.Consumption != 365 {
		t.Errorf("got %+v", f)
	}
}
