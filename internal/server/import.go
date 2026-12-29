package server

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/derrobin154/VerbrauchsTracker/internal/calc"
)

const importLimit = 10000

type importInput struct {
	Readings []struct {
		Date     string   `json:"date"`
		Value    *float64 `json:"value"`
		NewStart *float64 `json:"new_start"`
		Note     string   `json:"note"`
	} `json:"readings"`
	// Confirm stores the readings although the meter falls between two of them.
	Confirm bool `json:"confirm"`
}

// importReadings adds many readings at once, all or none. Days that already
// have a reading are left as they are, so the same file can be sent again.
func (s *Server) importReadings(w http.ResponseWriter, r *http.Request) error {
	meterID, err := pathID(r)
	if err != nil {
		return err
	}
	var in importInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if len(in.Readings) == 0 || len(in.Readings) > importLimit {
		return invalid(fmt.Sprintf("readings must have between 1 and %d entries.", importLimit))
	}
	type entry struct {
		calc.Reading
		note string
	}
	entries := make([]entry, len(in.Readings))
	for i, v := range in.Readings {
		one := readingInput{Date: v.Date, Value: v.Value, NewStart: v.NewStart, Note: v.Note}
		parsed, err := s.parseReading(&one)
		if err != nil {
			var e apiError
			if errors.As(err, &e) {
				e.Message = fmt.Sprintf("Entry %d: %s", i+1, e.Message)
				return e
			}
			return err
		}
		entries[i] = entry{parsed, one.Note}
	}
	slices.SortFunc(entries, func(a, b entry) int { return a.Date.Compare(b.Date) })
	for i := 1; i < len(entries); i++ {
		if entries[i].Date.Equal(entries[i-1].Date) {
			return invalid("There are two entries for " + date(entries[i].Date) + ".")
		}
	}

	var added []entry
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(r.Context(), `SELECT true FROM meters WHERE id = $1 FOR UPDATE`, meterID).Scan(&ok); err != nil {
			return err
		}
		all, err := storedReadings(r.Context(), tx, meterID, 0)
		if err != nil {
			return err
		}
		isNew := map[time.Time]bool{}
		for _, v := range all {
			isNew[v.Date] = false
		}
		for _, v := range entries {
			if _, taken := isNew[v.Date]; !taken {
				isNew[v.Date] = true
				all = append(all, v.Reading)
				added = append(added, v)
			}
		}
		if !in.Confirm {
			slices.SortFunc(all, func(a, b calc.Reading) int { return a.Date.Compare(b.Date) })
			for i := 1; i < len(all); i++ {
				if (isNew[all[i].Date] || isNew[all[i-1].Date]) && all[i].Value < all[i-1].Base() {
					return conflict("lower_than_previous", fmt.Sprintf("The value on %s is lower than the reading before (%s).",
						date(all[i].Date), plain(all[i-1].Base())))
				}
			}
		}
		_, err = tx.CopyFrom(r.Context(), pgx.Identifier{"readings"},
			[]string{"meter_id", "read_on", "value", "new_start", "note", "created_by"},
			pgx.CopyFromSlice(len(added), func(i int) ([]any, error) {
				v := added[i]
				return []any{meterID, v.Date, v.Value, v.NewStart, v.note, caller(r).user.ID}, nil
			}))
		return err
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]int{"imported": len(added), "skipped": len(entries) - len(added)})
}
