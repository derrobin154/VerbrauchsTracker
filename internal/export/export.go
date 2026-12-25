// Package export writes tables as CSV and PDF in German or English.
package export

import (
	"bytes"
	"encoding/csv"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// Lang is an output language, "de" or "en".
type Lang string

// ParseLang falls back to English for unknown values.
func ParseLang(v string) Lang {
	if strings.HasPrefix(strings.ToLower(v), "de") {
		return "de"
	}
	return "en"
}

// T picks the text for the language.
func (l Lang) T(de, en string) string {
	if l == "de" {
		return de
	}
	return en
}

// Date formats a calendar day.
func (l Lang) Date(t time.Time) string { return t.Format(l.T("02.01.2006", "2006-01-02")) }

// Number formats with grouping and up to four decimals, for people to read.
func (l Lang) Number(v float64) string {
	s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	whole, frac, _ := strings.Cut(s, ".")
	if len(frac) > 4 {
		whole, frac, _ = strings.Cut(strconv.FormatFloat(math.Abs(v), 'f', 4, 64), ".")
	}
	var b strings.Builder
	if v < 0 {
		b.WriteByte('-')
	}
	for i, c := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(l.T(".", ","))
		}
		b.WriteRune(c)
	}
	if frac != "" {
		b.WriteString(l.T(",", ".") + frac)
	}
	return b.String()
}

// Cell is a table entry: text, a number or empty.
type Cell struct {
	text   string
	number *float64
	sign   bool
	suffix string
}

// Text makes a text cell.
func Text(s string) Cell { return Cell{text: s} }

// Num makes a number cell.
func Num(v float64) Cell { return Cell{number: &v} }

// Change makes a number cell with an explicit sign, or an empty one for nil.
func Change(v *float64) Cell { return Cell{number: v, sign: true} }

// Percent is like Change with a percent sign in print.
func Percent(v *float64) Cell { return Cell{number: v, sign: true, suffix: " %"} }

// Column describes a table column. Width is a share of the page width.
type Column struct {
	Title string
	Width float64
	Right bool
	// PrintOnly and DataOnly restrict the column to PDF or CSV.
	PrintOnly, DataOnly bool
}

// Section is a titled block of rows.
type Section struct {
	Title    string
	Subtitle string
	Rows     [][]Cell
}

// Table is a complete document.
type Table struct {
	Lang     Lang
	Title    string
	Subtitle string
	Columns  []Column
	Sections []Section
	Note     string
	Created  time.Time
}

// CSV writes all sections as one flat table. German files use the separators
// that Excel expects there.
func (t *Table) CSV(w io.Writer) error {
	if _, err := io.WriteString(w, "\ufeff"); err != nil {
		return err
	}
	c := csv.NewWriter(w)
	c.UseCRLF = true
	if t.Lang == "de" {
		c.Comma = ';'
	}
	var head []string
	for _, col := range t.Columns {
		if !col.PrintOnly {
			head = append(head, col.Title)
		}
	}
	if err := c.Write(head); err != nil {
		return err
	}
	for _, s := range t.Sections {
		for _, row := range s.Rows {
			var out []string
			for i, cell := range row {
				if !t.Columns[i].PrintOnly {
					out = append(out, cell.csv(t.Lang))
				}
			}
			if err := c.Write(out); err != nil {
				return err
			}
		}
	}
	c.Flush()
	return c.Error()
}

func (c Cell) csv(l Lang) string {
	if c.number != nil {
		return strings.Replace(strconv.FormatFloat(*c.number, 'f', -1, 64), ".", l.T(",", "."), 1)
	}
	// Spreadsheets would run text such as =HYPERLINK(...) as a formula.
	if c.text != "" && strings.ContainsRune("=+-@\t\r", rune(c.text[0])) {
		return "'" + c.text
	}
	return c.text
}

func (c Cell) print(l Lang) string {
	if c.number == nil {
		if c.sign {
			return "–"
		}
		return c.text
	}
	s := l.Number(*c.number)
	if c.sign && *c.number > 0 {
		s = "+" + s
	}
	return s + c.suffix
}

const (
	margin    = 15.0
	rowHeight = 6.5
)

// PDF writes an A4 document.
func (t *Table) PDF(w io.Writer) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, margin, margin)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddUTF8FontFromBytes("go", "", goregular.TTF)
	pdf.AddUTF8FontFromBytes("go", "B", gobold.TTF)
	pdf.SetTitle(printable(t.Title), true)
	pdf.SetCreator("VerbrauchsTracker", true)
	pdf.SetCreationDate(t.Created)
	pageW, pageH := pdf.GetPageSize()
	width, bottom := pageW-2*margin, pageH-margin-8

	pdf.AliasNbPages("{pages}")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-margin)
		pdf.SetFont("go", "", 8)
		pdf.SetTextColor(110, 110, 110)
		pdf.CellFormat(width/2, 5, t.Lang.T("Erstellt am ", "Created on ")+t.Lang.Date(t.Created), "", 0, "L", false, 0, "")
		pdf.CellFormat(width/2, 5, t.Lang.T("Seite ", "Page ")+strconv.Itoa(pdf.PageNo())+t.Lang.T(" von ", " of ")+"{pages}", "", 0, "R", false, 0, "")
	})

	var cols []int
	total := 0.0
	for i, c := range t.Columns {
		if !c.DataOnly {
			cols = append(cols, i)
			total += c.Width
		}
	}
	fit := func(s string, w float64) string {
		s = printable(s)
		if pdf.GetStringWidth(s) <= w {
			return s
		}
		r := []rune(s)
		for len(r) > 0 && pdf.GetStringWidth(string(r)+"…") > w {
			r = r[:len(r)-1]
		}
		return string(r) + "…"
	}
	line := func(style string, texts func(i int) string) {
		pdf.SetFont("go", style, 9)
		for _, i := range cols {
			w := t.Columns[i].Width / total * width
			align := "L"
			if t.Columns[i].Right {
				align = "R"
			}
			pdf.CellFormat(w, rowHeight, fit(texts(i), w-2), "B", 0, align, false, 0, "")
		}
		pdf.Ln(rowHeight)
	}
	head := func() {
		pdf.SetTextColor(90, 90, 90)
		pdf.SetDrawColor(120, 120, 120)
		line("B", func(i int) string { return t.Columns[i].Title })
		pdf.SetTextColor(25, 25, 25)
		pdf.SetDrawColor(222, 222, 222)
	}

	pdf.AddPage()
	pdf.SetTextColor(25, 25, 25)
	pdf.SetFont("go", "B", 18)
	pdf.CellFormat(width, 9, fit(t.Title, width), "", 1, "L", false, 0, "")
	pdf.SetFont("go", "", 10)
	pdf.SetTextColor(90, 90, 90)
	pdf.CellFormat(width, 6, fit(t.Subtitle, width), "", 1, "L", false, 0, "")

	for _, s := range t.Sections {
		// Keep the heading together with at least two rows.
		if pdf.GetY()+20+3*rowHeight > bottom {
			pdf.AddPage()
		} else {
			pdf.Ln(6)
		}
		if s.Title != "" {
			pdf.SetTextColor(25, 25, 25)
			pdf.SetFont("go", "B", 12)
			pdf.CellFormat(width, 6, fit(s.Title, width), "", 1, "L", false, 0, "")
		}
		if s.Subtitle != "" {
			pdf.SetTextColor(90, 90, 90)
			pdf.SetFont("go", "", 9)
			pdf.CellFormat(width, 5, fit(s.Subtitle, width), "", 1, "L", false, 0, "")
		}
		pdf.Ln(1)
		head()
		for _, row := range s.Rows {
			if pdf.GetY()+rowHeight > bottom {
				pdf.AddPage()
				head()
			}
			line("", func(i int) string { return row[i].print(t.Lang) })
		}
	}
	if len(t.Sections) == 0 {
		pdf.Ln(8)
		pdf.CellFormat(width, 6, t.Lang.T("Keine Daten im gewählten Zeitraum.", "No data in the selected period."), "", 1, "L", false, 0, "")
	}
	if t.Note != "" {
		if pdf.GetY()+20 > bottom {
			pdf.AddPage()
		}
		pdf.Ln(5)
		pdf.SetFont("go", "", 8)
		pdf.SetTextColor(90, 90, 90)
		pdf.MultiCell(width, 4, printable(t.Note), "", "L", false)
	}
	// Render completely first, so an error does not end up inside a download.
	var b bytes.Buffer
	if err := pdf.Output(&b); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

// printable replaces what the PDF library cannot draw: line breaks and
// characters outside the basic plane, such as emoji.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			return ' '
		case r < ' ':
			return -1
		case r > 0xFFFF:
			return '?'
		}
		return r
	}, s)
}
