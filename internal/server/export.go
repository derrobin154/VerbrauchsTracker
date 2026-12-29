package server

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/derrobin154/VerbrauchsTracker/internal/export"
)

func (s *Server) exportReadingsCSV(w http.ResponseWriter, r *http.Request) error {
	return s.exportReadings(w, r, "csv")
}

func (s *Server) exportReadingsPDF(w http.ResponseWriter, r *http.Request) error {
	return s.exportReadings(w, r, "pdf")
}

func (s *Server) exportYearlyCSV(w http.ResponseWriter, r *http.Request) error {
	return s.exportYearly(w, r, "csv")
}

func (s *Server) exportYearlyPDF(w http.ResponseWriter, r *http.Request) error {
	return s.exportYearly(w, r, "pdf")
}

func optionalDate(r *http.Request, name string) (time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return t, invalid(name + " must have the form YYYY-MM-DD.")
	}
	return t, nil
}

func (s *Server) exportReadings(w http.ResponseWriter, r *http.Request, format string) error {
	l := export.ParseLang(r.URL.Query().Get("lang"))
	from, err := optionalDate(r, "from")
	if err != nil {
		return err
	}
	to, err := optionalDate(r, "to")
	if err != nil {
		return err
	}
	if !from.IsZero() && !to.IsZero() && to.Before(from) {
		return invalid("to must not be before from.")
	}
	meters, err := s.filterMeters(r)
	if err != nil {
		return err
	}
	t := export.Table{
		Lang: l, Title: l.T("Ablesungen", "Meter readings"), Created: s.now(),
		Columns: []export.Column{
			{Title: l.T("Zähler", "Meter"), DataOnly: true},
			{Title: l.T("Art", "Kind"), DataOnly: true},
			{Title: l.T("Zählernummer", "Serial number"), DataOnly: true},
			{Title: l.T("Einheit", "Unit"), DataOnly: true},
			{Title: l.T("Datum", "Date"), Width: 20},
			{Title: l.T("Stand", "Reading"), Width: 24, Right: true},
			{Title: l.T("Neuer Startwert", "New start value"), DataOnly: true},
			{Title: l.T("Verbrauch", "Consumption"), Width: 24, Right: true},
			{Title: l.T("Tage", "Days"), Width: 11, Right: true},
			{Title: l.T("Pro Tag", "Per day"), Width: 20, Right: true},
			{Title: l.T("Änderung", "Change"), Width: 24, Right: true},
			{Title: l.T("Änderung %", "Change %"), Width: 22, Right: true},
			{Title: "  " + l.T("Notiz", "Note"), Width: 35, PrintOnly: true},
			{Title: l.T("Notiz", "Note"), DataOnly: true},
		},
	}
	costs := slices.ContainsFunc(meters, func(m *meter) bool { return m.CostMode != "none" })
	if costs {
		t.Columns = append(t.Columns, export.Column{Title: costTitle(l), Width: 22, Right: true})
	}
	switch {
	case !from.IsZero() && !to.IsZero():
		t.Subtitle = l.Date(from) + l.T(" bis ", " to ") + l.Date(to)
	case !from.IsZero():
		t.Subtitle = l.T("Ab ", "From ") + l.Date(from)
	case !to.IsZero():
		t.Subtitle = l.T("Bis ", "Until ") + l.Date(to)
	default:
		t.Subtitle = l.T("Alle Ablesungen", "All readings")
	}
	for _, m := range meters {
		sec := export.Section{Title: m.Name, Subtitle: m.describe(l)}
		for _, v := range m.readings {
			if v.day.Before(from) || !to.IsZero() && v.day.After(to) {
				continue
			}
			note := v.Note
			newStart := export.Text("")
			if v.NewStart != nil {
				newStart = export.Num(*v.NewStart)
				note = l.T("Zählerwechsel, neu ab ", "Meter exchanged, new from ") + l.Number(*v.NewStart)
				if v.Note != "" {
					note += "; " + v.Note
				}
			}
			row := []export.Cell{export.Text(m.Name), export.Text(kindName(m.Kind, l)), export.Text(m.Serial), export.Text(m.Unit),
				export.Text(l.Date(v.day)), export.Num(v.Value), newStart}
			if p := v.Period; p != nil {
				row = append(row, export.Num(p.Consumption), export.Num(float64(p.Days)), export.Num(p.PerDay),
					export.Change(p.Change), export.Percent(p.ChangePct))
			} else {
				row = append(row, export.Text(""), export.Text(""), export.Text(""), export.Text(""), export.Text(""))
			}
			row = append(row, export.Text("  "+note), export.Text(v.Note))
			if costs {
				var cost *float64
				if v.Period != nil {
					cost = v.Period.Cost
				}
				row = append(row, costCell(cost))
			}
			sec.Rows = append(sec.Rows, row)
		}
		if len(sec.Rows) > 0 {
			t.Sections = append(t.Sections, sec)
		}
	}
	return send(w, &t, l.T("ablesungen", "readings")+"_"+date(s.today()), format)
}

func costTitle(l export.Lang) string { return l.T("Kosten €", "Cost €") }

func costCell(v *float64) export.Cell {
	if v == nil {
		return export.Text("")
	}
	return export.Num(*v)
}

func (m *meter) describe(l export.Lang) string {
	out := kindName(m.Kind, l) + ", " + m.Unit
	if m.Serial != "" {
		out += l.T(", Nr. ", ", no. ") + m.Serial
	}
	if m.Location != "" {
		out += ", " + m.Location
	}
	return out
}

func (s *Server) exportYearly(w http.ResponseWriter, r *http.Request, format string) error {
	l := export.ParseLang(r.URL.Query().Get("lang"))
	report, only, err := s.yearly(r)
	if err != nil {
		return err
	}
	name := l.T("jahreswerte", "yearly")
	t := export.Table{
		Lang: l, Title: l.T("Jahreswerte", "Yearly report"), Subtitle: l.T("Alle Jahre", "All years"), Created: s.now(),
		Columns: []export.Column{
			{Title: l.T("Zähler", "Meter"), DataOnly: true},
			{Title: l.T("Art", "Kind"), DataOnly: true},
			{Title: l.T("Zählernummer", "Serial number"), DataOnly: true},
			{Title: l.T("Einheit", "Unit"), DataOnly: true},
			{Title: l.T("Jahr", "Year"), Width: 14},
			{Title: l.T("Verbrauch", "Consumption"), Width: 28, Right: true},
			{Title: l.T("Pro Tag", "Per day"), Width: 24, Right: true},
			{Title: l.T("Änderung", "Change"), Width: 28, Right: true},
			{Title: l.T("Änderung %", "Change %"), Width: 24, Right: true},
			{Title: l.T("Tage erfasst", "Days covered"), Width: 24, Right: true},
			{Title: "  Status", Width: 28, PrintOnly: true},
			{Title: "Status", DataOnly: true},
		},
		Note: l.T("Liegt eine Ablesung nicht genau am Jahreswechsel, wird der Verbrauch nach Tagen auf beide Jahre verteilt. "+
			"Die Änderung zum Vorjahr erscheint nur, wenn beide Jahre vollständig erfasst sind.",
			"If a reading was not taken exactly at New Year, the consumption is split between both years by days. "+
				"The change to the previous year is only shown if both years are completely covered."),
	}
	costs := slices.ContainsFunc(report, func(m meterReport) bool {
		return slices.ContainsFunc(m.Years, func(y year) bool { return y.Cost != nil })
	})
	if costs {
		t.Columns = append(t.Columns, export.Column{Title: costTitle(l), Width: 24, Right: true})
	}
	if only != 0 {
		t.Title = fmt.Sprintf("%s %d", l.T("Jahresbericht", "Annual report"), only)
		t.Subtitle = l.T("Verbrauch je Zähler mit Vergleich zum Vorjahr", "Consumption per meter compared with the previous year")
		name = fmt.Sprintf("%s_%d", l.T("jahresbericht", "annual-report"), only)
	}
	for _, m := range report {
		info := meter{meterInput: meterInput{Kind: m.Kind, Unit: m.Unit, Serial: m.Serial}}
		sec := export.Section{Title: m.Name, Subtitle: info.describe(l)}
		for _, y := range m.Years {
			state := l.T("vollständig", "complete")
			if !y.Complete {
				state = l.T("unvollständig", "incomplete")
			}
			row := []export.Cell{export.Text(m.Name), export.Text(kindName(m.Kind, l)), export.Text(m.Serial), export.Text(m.Unit),
				export.Text(fmt.Sprint(y.Year)), export.Num(y.Consumption), export.Num(y.PerDay), export.Change(y.Change), export.Percent(y.ChangePct),
				export.Num(float64(y.DaysCovered)), export.Text("  " + state), export.Text(state)}
			if costs {
				row = append(row, costCell(y.Cost))
			}
			sec.Rows = append(sec.Rows, row)
		}
		t.Sections = append(t.Sections, sec)
	}
	return send(w, &t, name, format)
}

func send(w http.ResponseWriter, t *export.Table, name, format string) error {
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, name, format))
	if format == "pdf" {
		w.Header().Set("Content-Type", "application/pdf")
		return t.PDF(w)
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	return t.CSV(w)
}

// kindName translates the built-in kinds, anything else was typed by a user.
func kindName(kind string, l export.Lang) string {
	switch kind {
	case "electricity":
		return l.T("Strom", "Electricity")
	case "gas":
		return "Gas"
	case "water":
		return l.T("Wasser", "Water")
	case "heat":
		return l.T("Wärme", "Heat")
	}
	return kind
}
