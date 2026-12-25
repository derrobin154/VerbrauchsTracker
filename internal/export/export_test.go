package export

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestNumber(t *testing.T) {
	for _, c := range []struct {
		v      float64
		de, en string
	}{
		{1234567.891, "1.234.567,891", "1,234,567.891"},
		{-1000, "-1.000", "-1,000"},
		{0.5, "0,5", "0.5"},
		{999, "999", "999"},
		{1.0 / 3, "0,3333", "0.3333"},
	} {
		if got := Lang("de").Number(c.v); got != c.de {
			t.Errorf("de: got %s, want %s", got, c.de)
		}
		if got := Lang("en").Number(c.v); got != c.en {
			t.Errorf("en: got %s, want %s", got, c.en)
		}
	}
}

func table(rows int) *Table {
	up := 12.5
	t := &Table{
		Lang: "de", Title: "Ablesungen", Subtitle: "Alle", Created: time.Now(), Note: "Hinweis",
		Columns: []Column{{Title: "Zähler", Width: 2, DataOnly: true}, {Title: "Notiz", Width: 2}, {Title: "Änderung", Width: 1, Right: true}},
	}
	s := Section{Title: "Küche 🚰 Žluťoučký", Subtitle: "m³"}
	for range rows {
		s.Rows = append(s.Rows, []Cell{Text("Küche"), Text("=1+1; \"x\"\n🚰"), Percent(&up)})
	}
	t.Sections = []Section{s}
	return t
}

func TestCSV(t *testing.T) {
	var b bytes.Buffer
	if err := table(1).CSV(&b); err != nil {
		t.Fatal(err)
	}
	want := "\ufeffZähler;Notiz;Änderung\r\nKüche;\"'=1+1; \"\"x\"\"\r\n🚰\";12,5\r\n"
	if b.String() != want {
		t.Errorf("got  %q\nwant %q", b.String(), want)
	}
}

func TestPDF(t *testing.T) {
	for _, rows := range []int{0, 1, 200} {
		var b bytes.Buffer
		if err := table(rows).PDF(&b); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(b.String(), "%PDF-") {
			t.Error("not a PDF")
		}
	}
}
