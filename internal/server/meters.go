package server

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/derrobin154/VerbrauchsTracker/internal/calc"
)

var intervals = []string{"weekly", "monthly", "quarterly", "yearly"}

var costModes = []string{"none", "price", "budget"}

var colorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)

type meterInput struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Unit     string `json:"unit"`
	Serial   string `json:"serial"`
	Location string `json:"location"`
	Interval string `json:"interval"`
	// Color of the frame as #rrggbb, or empty for the default.
	Color string `json:"color"`
	// WarnPct is how many percent above usual consumption counts as high, or 0
	// for never. Without it a new meter gets the default and others keep theirs.
	WarnPct  *int `json:"warn_pct"`
	Archived bool `json:"archived"`
	costInput
}

// costInput holds amounts in euros. Fields that the mode does not use are 0.
type costInput struct {
	// CostMode is none, price, or budget for a price with advance payments.
	CostMode        string  `json:"cost_mode"`
	UnitPrice       float64 `json:"unit_price"`
	BaseFee         float64 `json:"base_fee"`
	Payment         float64 `json:"payment"`
	PaymentsPerYear int     `json:"payments_per_year"`
	// BillingStart is the first day of any billing year, empty without budget.
	BillingStart string `json:"billing_start"`
}

func (in *costInput) validate() error {
	if in.CostMode == "" {
		in.CostMode = "none"
	}
	if !slices.Contains(costModes, in.CostMode) {
		return invalid("cost_mode must be one of " + strings.Join(costModes, ", ") + ".")
	}
	for _, f := range []struct {
		v     float64
		name  string
		limit float64
	}{{in.UnitPrice, "unit_price", 1e6}, {in.BaseFee, "base_fee", 1e6}, {in.Payment, "payment", 1e6}} {
		if f.v < 0 || f.v > f.limit {
			return invalid(f.name + " must be a number from 0 to 1000000.")
		}
	}
	switch in.CostMode {
	case "none":
		*in = costInput{CostMode: "none", PaymentsPerYear: 12}
	case "price":
		*in = costInput{CostMode: "price", UnitPrice: in.UnitPrice, PaymentsPerYear: 12}
	case "budget":
		if in.PaymentsPerYear == 0 {
			in.PaymentsPerYear = 12
		}
		if in.PaymentsPerYear < 1 || in.PaymentsPerYear > 12 {
			return invalid("payments_per_year must be a number from 1 to 12.")
		}
		if t, err := time.Parse(time.DateOnly, in.BillingStart); err != nil || t.Year() < 1900 {
			return invalid("billing_start must have the form YYYY-MM-DD.")
		}
	}
	if in.CostMode != "none" && in.UnitPrice == 0 {
		return invalid("unit_price must be greater than 0.")
	}
	return nil
}

func (in *costInput) tariff() calc.Tariff {
	start, _ := time.Parse(time.DateOnly, in.BillingStart)
	return calc.Tariff{UnitPrice: in.UnitPrice, BaseFee: in.BaseFee, Payment: in.Payment, Payments: in.PaymentsPerYear, Start: start}
}

// cost returns nil for a meter without a price.
func (in *costInput) cost(consumption float64, days int) *float64 {
	if in.CostMode == "none" {
		return nil
	}
	v := in.tariff().Cost(consumption, days)
	return &v
}

func (in *meterInput) validate() error {
	for _, f := range []struct {
		v        *string
		name     string
		limit    int
		required bool
	}{
		{&in.Name, "name", 100, true}, {&in.Kind, "kind", 50, true}, {&in.Unit, "unit", 20, true},
		{&in.Serial, "serial", 100, false}, {&in.Location, "location", 100, false},
	} {
		if err := checkText(f.v, f.name, f.limit, f.required); err != nil {
			return err
		}
	}
	if !slices.Contains(intervals, in.Interval) {
		return invalid("interval must be one of " + strings.Join(intervals, ", ") + ".")
	}
	in.Color = strings.ToLower(strings.TrimSpace(in.Color))
	if in.Color != "" && !colorPattern.MatchString(in.Color) {
		return invalid("color must have the form #rrggbb or be empty.")
	}
	if in.WarnPct != nil && (*in.WarnPct < 0 || *in.WarnPct > 1000) {
		return invalid("warn_pct must be between 0 and 1000.")
	}
	return in.costInput.validate()
}

// seasonal meters depend on the weather so much that only the same time last
// year is a fair comparison.
func seasonal(kind string) bool { return kind == "gas" || kind == "heat" }

type meter struct {
	ID int64 `json:"id"`
	meterInput
	LastReading *readingRef `json:"last_reading"`
	// NextDue is empty until the first reading.
	NextDue string `json:"next_due,omitempty"`
	Due     bool   `json:"due"`
	// Recent holds up to twelve of the latest periods, oldest first.
	Recent []period `json:"recent"`
	// Forecast is only set with advance payments and at least two readings.
	Forecast *forecast `json:"forecast"`

	readings []reading
}

type readingRef struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
	// Base is what the next reading is compared with: the value, or the start
	// value of the new meter after an exchange.
	Base float64 `json:"base"`
}

type forecast struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Until is the day up to which the cost is known, empty without a reading
	// in this billing year.
	Until            string  `json:"until"`
	Consumption      float64 `json:"consumption"`
	Cost             float64 `json:"cost"`
	CostSoFar        float64 `json:"cost_so_far"`
	Payments         float64 `json:"payments"`
	Difference       float64 `json:"difference"`
	SuggestedPayment float64 `json:"suggested_payment"`
	Basis            string  `json:"basis"`
}

func toForecast(f *calc.Forecast) *forecast {
	if f == nil {
		return nil
	}
	out := &forecast{From: date(f.From), To: date(f.To), Consumption: f.Consumption, Cost: f.Cost, CostSoFar: f.CostSoFar,
		Payments: f.Paid, Difference: f.Difference, SuggestedPayment: f.Suggested, Basis: "average"}
	if !f.Until.IsZero() {
		out.Until = date(f.Until)
	}
	if f.LastYear {
		out.Basis = "last_year"
	}
	return out
}

type period struct {
	From            string   `json:"from"`
	To              string   `json:"to"`
	Days            int      `json:"days"`
	Consumption     float64  `json:"consumption"`
	PerDay          float64  `json:"per_day"`
	Change          *float64 `json:"change"`
	ChangePct       *float64 `json:"change_pct"`
	PerDayChangePct *float64 `json:"per_day_change_pct"`
	// LastYear is the consumption in the same days one year earlier.
	LastYear          *float64 `json:"last_year"`
	LastYearChange    *float64 `json:"last_year_change"`
	LastYearChangePct *float64 `json:"last_year_change_pct"`
	// Usual is what would be normal, and High whether that is far exceeded.
	Usual *float64 `json:"usual"`
	High  bool     `json:"high"`
	// Cost is nil for a meter without a price.
	Cost *float64 `json:"cost"`
}

func (m *meter) toPeriod(all []calc.Period, i int) period {
	p := all[i]
	out := period{From: date(p.From), To: date(p.To), Days: p.Days, Consumption: p.Consumption, PerDay: p.PerDay,
		Change: p.Change, ChangePct: p.ChangePct, PerDayChangePct: p.PerDayChange,
		LastYear: calc.LastYear(all, i), Usual: calc.Usual(all, i, seasonal(m.Kind)),
		Cost: m.cost(p.Consumption, p.Days)}
	if out.LastYear != nil {
		change := calc.Round(p.Consumption - *out.LastYear)
		out.LastYearChange, out.LastYearChangePct = &change, calc.PercentChange(p.Consumption, *out.LastYear)
	}
	out.High = calc.High(p.Consumption, out.Usual, *m.WarnPct)
	return out
}

type reading struct {
	ID       int64    `json:"id"`
	MeterID  int64    `json:"meter_id"`
	Date     string   `json:"date"`
	Value    float64  `json:"value"`
	NewStart *float64 `json:"new_start"`
	Note     string   `json:"note"`
	Photos   []int64  `json:"photos"`
	// Period is the consumption since the preceding reading.
	Period *period `json:"period"`

	day time.Time
}

func (r reading) calc() calc.Reading {
	return calc.Reading{Date: r.day, Value: r.Value, NewStart: r.NewStart}
}

func (m *meter) series() []calc.Reading {
	out := make([]calc.Reading, len(m.readings))
	for i, r := range m.readings {
		out[i] = r.calc()
	}
	return out
}

// total is the last reading as if the meter had never been exchanged. Until the
// first exchange it equals the reading.
func (m *meter) total() float64 {
	last := len(m.readings) - 1
	sum := m.readings[last].Value
	for _, r := range m.readings[:last] {
		sum += r.Value - r.calc().Base()
	}
	return calc.Round(sum)
}

func date(t time.Time) string { return t.Format(time.DateOnly) }

// today is the current calendar day in the server's time zone.
func (s *Server) today() time.Time {
	y, m, d := s.now().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// loadMeters returns meters with their readings and figures, all of them if id
// is 0.
func (s *Server) loadMeters(ctx context.Context, id int64) ([]*meter, error) {
	rows, err := s.db.Query(ctx, `SELECT id, name, kind, unit, serial, location, reading_interval, color, warn_pct, archived,
			cost_mode, unit_price::float8, base_fee::float8, payment::float8, payments_per_year,
			coalesce(to_char(billing_start, 'YYYY-MM-DD'), '')
		FROM meters WHERE $1 = 0 OR id = $1 ORDER BY archived, lower(name), id`, id)
	if err != nil {
		return nil, err
	}
	byID := map[int64]*meter{}
	meters, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*meter, error) {
		m := &meter{Recent: []period{}}
		err := row.Scan(&m.ID, &m.Name, &m.Kind, &m.Unit, &m.Serial, &m.Location, &m.Interval, &m.Color, &m.WarnPct, &m.Archived,
			&m.CostMode, &m.UnitPrice, &m.BaseFee, &m.Payment, &m.PaymentsPerYear, &m.BillingStart)
		byID[m.ID] = m
		return m, err
	})
	if err != nil {
		return nil, err
	}
	if id != 0 && len(meters) == 0 {
		return nil, errNotFound
	}
	rows, err = s.db.Query(ctx, `SELECT r.id, r.meter_id, r.read_on, r.value::float8, r.new_start::float8, r.note,
			ARRAY(SELECT p.id FROM photos p WHERE p.reading_id = r.id ORDER BY p.id)
		FROM readings r WHERE $1 = 0 OR r.meter_id = $1 ORDER BY r.meter_id, r.read_on`, id)
	if err != nil {
		return nil, err
	}
	readings, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (reading, error) {
		var r reading
		err := row.Scan(&r.ID, &r.MeterID, &r.day, &r.Value, &r.NewStart, &r.Note, &r.Photos)
		r.Date = date(r.day)
		return r, err
	})
	if err != nil {
		return nil, err
	}
	for _, r := range readings {
		if m := byID[r.MeterID]; m != nil { // nil if created in between
			m.readings = append(m.readings, r)
		}
	}
	for _, m := range meters {
		m.derive(s.today())
	}
	return meters, nil
}

func (m *meter) derive(today time.Time) {
	m.Due = !m.Archived
	n := len(m.readings)
	if n == 0 {
		return
	}
	last := m.readings[n-1]
	m.LastReading = &readingRef{Date: last.Date, Value: last.Value, Base: last.calc().Base()}
	next := calc.NextDue(last.day, m.Interval)
	m.NextDue = date(next)
	m.Due = !m.Archived && !next.After(today)
	periods := calc.Periods(m.series())
	for i := range periods {
		v := m.toPeriod(periods, i)
		m.readings[i+1].Period = &v
		if i >= len(periods)-12 {
			m.Recent = append(m.Recent, v)
		}
	}
	if m.CostMode == "budget" && !m.Archived {
		m.Forecast = toForecast(calc.NewForecast(m.series(), m.tariff(), today))
	}
}

func (s *Server) loadMeter(r *http.Request) (*meter, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	meters, err := s.loadMeters(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return meters[0], nil
}

func (s *Server) listMeters(w http.ResponseWriter, r *http.Request) error {
	meters, err := s.loadMeters(r.Context(), 0)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, meters)
}

func (s *Server) getMeter(w http.ResponseWriter, r *http.Request) error {
	m, err := s.loadMeter(r)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, m)
}

func (s *Server) respondMeter(w http.ResponseWriter, r *http.Request, status int, id int64) error {
	meters, err := s.loadMeters(r.Context(), id)
	if err != nil {
		return err
	}
	return writeJSON(w, status, meters[0])
}

func (s *Server) createMeter(w http.ResponseWriter, r *http.Request) error {
	var in meterInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := in.validate(); err != nil {
		return err
	}
	var id int64
	if err := s.db.QueryRow(r.Context(), `INSERT INTO meters (name, kind, unit, serial, location, reading_interval, color, archived, warn_pct,
			cost_mode, unit_price, base_fee, payment, payments_per_year, billing_start)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, coalesce($9, 50),
			$10, $11, $12, $13, $14, nullif($15, '')::date) RETURNING id`,
		in.Name, in.Kind, in.Unit, in.Serial, in.Location, in.Interval, in.Color, in.Archived, in.WarnPct,
		in.CostMode, in.UnitPrice, in.BaseFee, in.Payment, in.PaymentsPerYear, in.BillingStart).Scan(&id); err != nil {
		return err
	}
	return s.respondMeter(w, r, http.StatusCreated, id)
}

func (s *Server) updateMeter(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in meterInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := in.validate(); err != nil {
		return err
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE meters SET name = $2, kind = $3, unit = $4, serial = $5, location = $6,
		reading_interval = $7, color = $8, archived = $9, warn_pct = coalesce($10, warn_pct),
		cost_mode = $11, unit_price = $12, base_fee = $13, payment = $14, payments_per_year = $15,
		billing_start = nullif($16, '')::date WHERE id = $1`,
		id, in.Name, in.Kind, in.Unit, in.Serial, in.Location, in.Interval, in.Color, in.Archived, in.WarnPct,
		in.CostMode, in.UnitPrice, in.BaseFee, in.Payment, in.PaymentsPerYear, in.BillingStart)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return s.respondMeter(w, r, http.StatusOK, id)
}

func (s *Server) deleteMeter(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.deleteWithPhotos(w, r, id, `SELECT p.file FROM photos p JOIN readings r ON r.id = p.reading_id WHERE r.meter_id = $1`,
		`DELETE FROM meters WHERE id = $1`)
}

// deleteWithPhotos removes a row and afterwards the photo files below it.
func (s *Server) deleteWithPhotos(w http.ResponseWriter, r *http.Request, id int64, selectFiles, deleteRow string) error {
	var files []string
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), selectFiles, id)
		if err != nil {
			return err
		}
		if files, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), deleteRow, id)
		if err == nil && tag.RowsAffected() == 0 {
			return errNotFound
		}
		return err
	})
	if err != nil {
		return err
	}
	for _, f := range files {
		s.photos.remove(f)
	}
	return noContent(w)
}

func (s *Server) listReadings(w http.ResponseWriter, r *http.Request) error {
	m, err := s.loadMeter(r)
	if err != nil {
		return err
	}
	out := slices.Clone(m.readings)
	slices.Reverse(out)
	if out == nil {
		out = []reading{}
	}
	return writeJSON(w, http.StatusOK, out)
}

type readingInput struct {
	Date     string   `json:"date"`
	Value    *float64 `json:"value"`
	NewStart *float64 `json:"new_start"`
	Note     string   `json:"note"`
	// Confirm stores the reading although it is lower than the one before or
	// higher than the one after.
	Confirm bool `json:"confirm"`
	// WarnHigh asks to refuse unusually high consumption unless confirmed. It
	// is optional so that automated readings are never held up by it.
	WarnHigh bool `json:"warn_high"`
}

const maxValue = 1e11

func (s *Server) parseReading(in *readingInput) (calc.Reading, error) {
	var out calc.Reading
	day, err := time.Parse(time.DateOnly, in.Date)
	if err != nil {
		return out, invalid("date must have the form YYYY-MM-DD.")
	}
	// One day of slack covers users in a time zone ahead of the server.
	if day.After(s.today().AddDate(0, 0, 1)) || day.Year() < 1900 {
		return out, apiError{Status: http.StatusBadRequest, Code: "date_in_future", Message: "The date must not be in the future."}
	}
	if in.Value == nil || *in.Value < 0 || *in.Value > maxValue {
		return out, invalid("value must be a number of 0 or more.")
	}
	if in.NewStart != nil && (*in.NewStart < 0 || *in.NewStart > maxValue) {
		return out, invalid("new_start must be a number of 0 or more.")
	}
	if err := checkText(&in.Note, "note", 1000, false); err != nil {
		return out, err
	}
	out = calc.Reading{Date: day, Value: calc.Round(*in.Value)}
	if in.NewStart != nil {
		v := calc.Round(*in.NewStart)
		out.NewStart = &v
	}
	return out, nil
}

// checkPlausible looks for a falling meter around the new reading. skip is the
// reading that is being edited.
func checkPlausible(ctx context.Context, tx pgx.Tx, meterID, skip int64, in calc.Reading) error {
	var before, after *float64
	if err := tx.QueryRow(ctx, `SELECT
		(SELECT coalesce(new_start, value)::float8 FROM readings
			WHERE meter_id = $1 AND id <> $2 AND read_on < $3 ORDER BY read_on DESC LIMIT 1),
		(SELECT value::float8 FROM readings
			WHERE meter_id = $1 AND id <> $2 AND read_on > $3 ORDER BY read_on LIMIT 1)`,
		meterID, skip, in.Date).Scan(&before, &after); err != nil {
		return err
	}
	if before != nil && in.Value < *before {
		return conflict("lower_than_previous", fmt.Sprintf("The value is lower than the previous reading (%s).", plain(*before)))
	}
	if after != nil && in.Base() > *after {
		return conflict("higher_than_next", fmt.Sprintf("The value is higher than the next reading (%s).", plain(*after)))
	}
	return nil
}

// highDetails lets the interface explain the warning.
type highDetails struct {
	Consumption float64 `json:"consumption"`
	Usual       float64 `json:"usual"`
}

// checkHigh compares the consumption up to the new reading with what is usual.
// skip is the reading that is being edited.
func checkHigh(ctx context.Context, tx pgx.Tx, meterID, skip int64, in calc.Reading) error {
	var kind string
	var warnPct int
	if err := tx.QueryRow(ctx, `SELECT kind, warn_pct FROM meters WHERE id = $1`, meterID).Scan(&kind, &warnPct); err != nil {
		return err
	}
	stored, err := storedReadings(ctx, tx, meterID, skip)
	if err != nil {
		return err
	}
	periods := calc.Periods(calc.Insert(stored, in))
	i := slices.IndexFunc(periods, func(p calc.Period) bool { return p.To.Equal(in.Date) })
	if i < 0 {
		return nil
	}
	usual := calc.Usual(periods, i, seasonal(kind))
	if !calc.High(periods[i].Consumption, usual, warnPct) {
		return nil
	}
	return apiError{Status: http.StatusConflict, Code: "high_consumption",
		Message: fmt.Sprintf("The consumption is unusually high (%s instead of about %s).", plain(periods[i].Consumption), plain(*usual)),
		Details: highDetails{periods[i].Consumption, *usual}}
}

func storedReadings(ctx context.Context, tx pgx.Tx, meterID, skip int64) ([]calc.Reading, error) {
	rows, err := tx.Query(ctx, `SELECT read_on, value::float8, new_start::float8 FROM readings
		WHERE meter_id = $1 AND id <> $2 ORDER BY read_on`, meterID, skip)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (calc.Reading, error) {
		var r calc.Reading
		err := row.Scan(&r.Date, &r.Value, &r.NewStart)
		return r, err
	})
}

func plain(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func readingConflict(err error) error {
	if violates(err, "readings_meter_id_read_on_key") {
		return conflict("date_taken", "There is already a reading for this day.")
	}
	return err
}

func (s *Server) respondReading(w http.ResponseWriter, r *http.Request, status int, meterID, id int64) error {
	meters, err := s.loadMeters(r.Context(), meterID)
	if err != nil {
		return err
	}
	for _, v := range meters[0].readings {
		if v.ID == id {
			return writeJSON(w, status, v)
		}
	}
	return errNotFound
}

func (s *Server) createReading(w http.ResponseWriter, r *http.Request) error {
	meterID, err := pathID(r)
	if err != nil {
		return err
	}
	var in readingInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	v, err := s.parseReading(&in)
	if err != nil {
		return err
	}
	var id int64
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		// The lock keeps a second request from slipping past the check.
		var ok bool
		if err := tx.QueryRow(r.Context(), `SELECT true FROM meters WHERE id = $1 FOR UPDATE`, meterID).Scan(&ok); err != nil {
			return err
		}
		if !in.Confirm {
			if err := checkPlausible(r.Context(), tx, meterID, 0, v); err != nil {
				return err
			}
			if in.WarnHigh {
				if err := checkHigh(r.Context(), tx, meterID, 0, v); err != nil {
					return err
				}
			}
		}
		return readingConflict(tx.QueryRow(r.Context(), `INSERT INTO readings (meter_id, read_on, value, new_start, note, created_by)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			meterID, v.Date, v.Value, v.NewStart, in.Note, caller(r).user.ID).Scan(&id))
	})
	if err != nil {
		return err
	}
	return s.respondReading(w, r, http.StatusCreated, meterID, id)
}

func (s *Server) updateReading(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in readingInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	v, err := s.parseReading(&in)
	if err != nil {
		return err
	}
	var meterID int64
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT m.id FROM meters m JOIN readings r ON r.meter_id = m.id
			WHERE r.id = $1 FOR UPDATE OF m`, id).Scan(&meterID); err != nil {
			return err
		}
		if !in.Confirm {
			if err := checkPlausible(r.Context(), tx, meterID, id, v); err != nil {
				return err
			}
			if in.WarnHigh {
				if err := checkHigh(r.Context(), tx, meterID, id, v); err != nil {
					return err
				}
			}
		}
		_, err := tx.Exec(r.Context(), `UPDATE readings SET read_on = $2, value = $3, new_start = $4, note = $5 WHERE id = $1`,
			id, v.Date, v.Value, v.NewStart, in.Note)
		return readingConflict(err)
	})
	if err != nil {
		return err
	}
	return s.respondReading(w, r, http.StatusOK, meterID, id)
}

func (s *Server) deleteReading(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.deleteWithPhotos(w, r, id, `SELECT file FROM photos WHERE reading_id = $1`, `DELETE FROM readings WHERE id = $1`)
}

type year struct {
	Year        int      `json:"year"`
	Consumption float64  `json:"consumption"`
	PerDay      float64  `json:"per_day"`
	DaysCovered int      `json:"days_covered"`
	Complete    bool     `json:"complete"`
	Change      *float64 `json:"change"`
	ChangePct   *float64 `json:"change_pct"`
	// Cost is nil for a meter without a price.
	Cost *float64 `json:"cost"`
}

func (m *meter) years() []year {
	in := calc.Years(m.series())
	out := make([]year, len(in))
	for i, y := range in {
		out[i] = year{y.Year, y.Consumption, y.PerDay, y.DaysCovered, y.Complete, y.Change, y.ChangePct, m.cost(y.Consumption, y.DaysCovered)}
	}
	return out
}

func (s *Server) meterYears(w http.ResponseWriter, r *http.Request) error {
	m, err := s.loadMeter(r)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, m.years())
}

type meterReport struct {
	MeterID int64  `json:"meter_id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Unit    string `json:"unit"`
	Serial  string `json:"serial"`
	Years   []year `json:"years"`
}

// yearly builds the report behind the overview and its exports.
func (s *Server) yearly(r *http.Request) ([]meterReport, int, error) {
	only := 0
	if v := r.URL.Query().Get("year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1900 || n > 9999 {
			return nil, 0, invalid("year must be a four-digit number.")
		}
		only = n
	}
	meters, err := s.filterMeters(r)
	if err != nil {
		return nil, 0, err
	}
	out := []meterReport{}
	for _, m := range meters {
		years := m.years()
		if only != 0 {
			years = slices.DeleteFunc(years, func(y year) bool { return y.Year != only })
		}
		if len(years) > 0 {
			out = append(out, meterReport{m.ID, m.Name, m.Kind, m.Unit, m.Serial, years})
		}
	}
	return out, only, nil
}

// filterMeters applies the optional meter_id parameter.
func (s *Server) filterMeters(r *http.Request) ([]*meter, error) {
	v := r.URL.Query().Get("meter_id")
	if v == "" {
		return s.loadMeters(r.Context(), 0)
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id < 1 {
		return nil, invalid("meter_id must be a number.")
	}
	return s.loadMeters(r.Context(), id)
}

func (s *Server) yearlyReport(w http.ResponseWriter, r *http.Request) error {
	report, _, err := s.yearly(r)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, report)
}

var errPhotoLimit = conflict("too_many_photos", "A reading can have up to 10 photos.")
