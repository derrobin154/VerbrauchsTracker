package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/jackc/pgx/v5"
	"gopkg.in/yaml.v3"

	"github.com/derrobin154/VerbrauchsTracker/internal/config"
	"github.com/derrobin154/VerbrauchsTracker/internal/db"
)

const password = "a long password"

// app is a running server with its own database schema.
type app struct {
	t      *testing.T
	server *Server
	url    string
}

// client is a browser or API consumer.
type client struct {
	*app
	http *http.Client
	key  string
}

func newApp(t *testing.T) *app {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	conn, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	pool, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	web := fstest.MapFS{"index.html": {Data: []byte("<title>app</title>")}, "assets/app.js": {Data: []byte("1")}}
	s, err := New(config.Config{DataDir: t.TempDir()}, "test", pool, web)
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC) }
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(func() {
		ts.Close()
		pool.Close()
		conn.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		conn.Close(ctx)
	})
	return &app{t: t, server: s, url: ts.URL}
}

func (a *app) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{app: a, http: &http.Client{Jar: jar}}
}

// admin sets up the first account and returns its session.
func (a *app) admin() *client {
	a.t.Helper()
	c := a.client()
	c.want(201, "POST", "/api/v1/setup", map[string]any{"username": "Robin", "password": password})
	return c
}

func (c *client) send(method, path string, body io.Reader, header map[string]string) (int, http.Header, []byte) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.url+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return res.StatusCode, res.Header, data
}

type object = map[string]any

// want sends JSON, checks the status and returns the decoded answer.
func (c *client) want(status int, method, path string, body any) any {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		r = bytes.NewReader(raw)
	}
	got, _, data := c.send(method, path, r, nil)
	if got != status {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, got, status, data)
	}
	var out any
	json.Unmarshal(data, &out)
	return out
}

func (c *client) wantCode(status int, code, method, path string, body any) {
	c.t.Helper()
	got := c.want(status, method, path, body).(object)["error"].(object)["code"]
	if got != code {
		c.t.Fatalf("%s %s: code %v, want %s", method, path, got, code)
	}
}

func (c *client) meter() string {
	c.t.Helper()
	m := c.want(201, "POST", "/api/v1/meters", object{"name": "Strom Haus", "kind": "electricity", "unit": "kWh", "interval": "monthly"}).(object)
	return fmt.Sprintf("/api/v1/meters/%.0f", m["id"])
}

func (c *client) reading(meter, date string, value float64) object {
	c.t.Helper()
	return c.want(201, "POST", meter+"/readings", object{"date": date, "value": value}).(object)
}

func TestSetupAndLogin(t *testing.T) {
	a := newApp(t)
	c := a.client()
	if s := c.want(200, "GET", "/api/v1/status", nil).(object); s["setup_required"] != true {
		t.Errorf("status: %v", s)
	}
	c.wantCode(401, "unauthorized", "GET", "/api/v1/meters", nil)
	c.wantCode(400, "weak_password", "POST", "/api/v1/setup", object{"username": "x", "password": "short"})
	robin := a.admin()
	c.wantCode(409, "already_set_up", "POST", "/api/v1/setup", object{"username": "evil", "password": password})
	c.wantCode(401, "bad_credentials", "POST", "/api/v1/auth/login", object{"username": "robin", "password": "wrong"})
	c.want(200, "POST", "/api/v1/auth/login", object{"username": "ROBIN", "password": password})
	c.want(200, "GET", "/api/v1/me", nil)

	// A new password ends the other session but not the own one.
	robin.wantCode(400, "bad_credentials", "POST", "/api/v1/me/password", object{"current": "nope", "new": "another password"})
	robin.want(204, "POST", "/api/v1/me/password", object{"current": password, "new": "another password"})
	robin.want(200, "GET", "/api/v1/me", nil)
	c.want(401, "GET", "/api/v1/me", nil)
	robin.want(204, "POST", "/api/v1/auth/logout", nil)
	robin.want(401, "GET", "/api/v1/me", nil)
}

func TestLoginThrottle(t *testing.T) {
	a := newApp(t)
	a.admin()
	c := a.client()
	for range 5 {
		c.want(401, "POST", "/api/v1/auth/login", object{"username": "robin", "password": "wrong"})
	}
	c.wantCode(429, "too_many_attempts", "POST", "/api/v1/auth/login", object{"username": "robin", "password": password})
}

func TestUserManagement(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	u := admin.want(201, "POST", "/api/v1/users", object{"username": "alex", "email": "alex@example.org", "role": "user", "password": password}).(object)
	path := fmt.Sprintf("/api/v1/users/%.0f", u["id"])
	admin.wantCode(409, "username_taken", "POST", "/api/v1/users", object{"username": "ALEX", "role": "user"})
	admin.wantCode(409, "email_taken", "POST", "/api/v1/users", object{"username": "b", "email": "Alex@example.org", "role": "user"})

	alex := a.client()
	alex.want(200, "POST", "/api/v1/auth/login", object{"username": "alex", "password": password})
	for _, rt := range a.server.routes() {
		if rt.access == adminOnly {
			alex.wantCode(403, "forbidden", rt.method, strings.Replace(rt.path, "{id}", "1", 1), object{})
		}
	}

	admin.wantCode(409, "last_admin", "DELETE", "/api/v1/users/1", nil)
	admin.wantCode(409, "last_admin", "PUT", "/api/v1/users/1", object{"username": "robin", "role": "user"})
	admin.wantCode(409, "last_admin", "PUT", "/api/v1/users/1", object{"username": "robin", "role": "admin", "active": false})

	// Deactivating locks the user out at once, and no password is needed to edit.
	admin.want(200, "PUT", path, object{"username": "alex", "role": "user", "active": false})
	alex.want(401, "GET", "/api/v1/me", nil)
	alex.want(401, "POST", "/api/v1/auth/login", object{"username": "alex", "password": password})
	admin.want(200, "PUT", path, object{"username": "alex", "role": "user", "active": true})
	alex.want(200, "POST", "/api/v1/auth/login", object{"username": "alex", "password": password})
	admin.want(204, "DELETE", path, nil)
	alex.want(401, "GET", "/api/v1/me", nil)
}

// adminOnly stays reachable where a variable is named admin.
const adminOnly = admin

func TestAPIKeys(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	meter := admin.meter()
	create := func(scope string, days int) (*client, string) {
		k := admin.want(201, "POST", "/api/v1/api-keys", object{"name": scope, "scope": scope, "expires_in_days": days}).(object)
		c := a.client()
		c.key = k["key"].(string)
		return c, fmt.Sprintf("/api/v1/api-keys/%.0f", k["id"])
	}
	read, readPath := create("read", 0)
	write, _ := create("write", 30)

	read.want(200, "GET", meter, nil)
	read.wantCode(403, "read_only", "POST", meter+"/readings", object{"date": "2026-01-01", "value": 1})
	write.want(201, "POST", meter+"/readings", object{"date": "2026-01-01", "value": 1})
	for _, rt := range a.server.routes() {
		if rt.access == adminOnly || rt.access == session {
			write.wantCode(403, "session_required", rt.method, strings.Replace(rt.path, "{id}", "1", 1), object{})
		}
	}
	if raw, _ := json.Marshal(admin.want(200, "GET", "/api/v1/api-keys", nil)); bytes.Contains(raw, []byte(read.key)) {
		t.Error("the list must not contain the key itself")
	}
	admin.want(204, "DELETE", readPath, nil)
	read.want(401, "GET", meter, nil)
	if _, err := a.server.db.Exec(context.Background(), `UPDATE api_keys SET expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	write.want(401, "GET", meter, nil)
}

func TestMeterColor(t *testing.T) {
	c := newApp(t).admin()
	m := c.meter()
	if got := c.want(200, "GET", m, nil).(object); got["color"] != "" {
		t.Errorf("default color: %v", got["color"])
	}
	in := object{"name": "Gas", "kind": "gas", "unit": "m³", "interval": "monthly", "color": "#E5484D"}
	if got := c.want(201, "POST", "/api/v1/meters", in).(object); got["color"] != "#e5484d" {
		t.Errorf("created with color: %v", got["color"])
	}
	c.want(200, "PUT", m, in)
	if got := c.want(200, "GET", m, nil).(object); got["color"] != "#e5484d" {
		t.Errorf("changed color: %v", got["color"])
	}
	for _, bad := range []string{"red", "#fff", "#12345g", "#e5484d;x"} {
		in["color"] = bad
		c.wantCode(400, "invalid", "PUT", m, in)
	}
	in["color"] = ""
	if got := c.want(200, "PUT", m, in).(object); got["color"] != "" {
		t.Errorf("removed color: %v", got["color"])
	}
}

func TestMeterCosts(t *testing.T) {
	c := newApp(t).admin()
	m := c.meter()
	c.reading(m, "2026-01-01", 1000)
	c.reading(m, "2026-02-01", 1310)
	get := func() object { return c.want(200, "GET", m, nil).(object) }
	cost := func(o object) any { return o["recent"].([]any)[0].(object)["cost"] }
	if got := get(); got["cost_mode"] != "none" || cost(got) != nil || got["forecast"] != nil {
		t.Errorf("default: %v", got)
	}

	in := object{"name": "Strom", "kind": "electricity", "unit": "kWh", "interval": "monthly", "cost_mode": "price"}
	c.wantCode(400, "invalid", "PUT", m, in) // no price
	in["unit_price"], in["base_fee"] = 0.3, 10
	c.want(200, "PUT", m, in)
	if got := get(); cost(got) != 93.0 || got["base_fee"] != 0.0 || got["forecast"] != nil {
		t.Errorf("price: %v", got)
	}

	in["cost_mode"], in["payment"] = "budget", 100
	c.wantCode(400, "invalid", "PUT", m, in) // no start
	in["billing_start"] = "2025-01-01"
	in["payments_per_year"] = 13
	c.wantCode(400, "invalid", "PUT", m, in)
	in["payments_per_year"] = 11
	c.want(200, "PUT", m, in)
	got := get()
	f := got["forecast"].(object)
	if cost(got) != 103.19 || f["cost"] != 1215.0 || f["payments"] != 1100.0 || f["difference"] != 115.0 || f["to"] != "2026-12-31" || f["basis"] != "average" {
		t.Errorf("budget: %v", got)
	}
	if y := c.want(200, "GET", m+"/years", nil).([]any)[0].(object); y["cost"] != 103.19 {
		t.Errorf("year: %v", y)
	}
	for _, p := range []string{"readings", "yearly"} {
		_, _, data := c.send("GET", "/api/v1/export/"+p+".csv?lang=de", nil, nil)
		if !bytes.Contains(data, []byte(";Kosten €\r\n")) || !bytes.Contains(data, []byte(";103,19\r\n")) {
			t.Errorf("%s: %s", p, data)
		}
		if status, _, _ := c.send("GET", "/api/v1/export/"+p+".pdf", nil, nil); status != 200 {
			t.Errorf("%s.pdf: %d", p, status)
		}
	}

	in["archived"] = true
	if got := c.want(200, "PUT", m, in).(object); got["forecast"] != nil {
		t.Errorf("archived: %v", got)
	}
	delete(in, "cost_mode")
	if got := c.want(200, "PUT", m, in).(object); got["cost_mode"] != "none" || got["billing_start"] != "" || cost(got) != nil {
		t.Errorf("removed: %v", got)
	}
}

func TestReadings(t *testing.T) {
	c := newApp(t).admin()
	c.wantCode(400, "invalid", "POST", "/api/v1/meters", object{"name": "x", "kind": "gas", "unit": "m³", "interval": "daily"})
	m := c.meter()
	if got := c.want(200, "GET", m, nil).(object); got["due"] != true || got["last_reading"] != nil {
		t.Errorf("a meter without readings is due: %v", got)
	}
	c.reading(m, "2026-01-01", 1000)
	c.reading(m, "2026-02-01", 1310.5)
	last := c.reading(m, "2026-03-01", 1590.5)
	if p := last["period"].(object); p["consumption"] != 280.0 || p["change"] != -30.5 || p["days"] != 28.0 {
		t.Errorf("period: %v", p)
	}
	if got := c.want(200, "GET", m, nil).(object); got["due"] != false || got["next_due"] != "2026-04-01" || len(got["recent"].([]any)) != 2 {
		t.Errorf("meter: %v", got)
	}

	c.wantCode(409, "date_taken", "POST", m+"/readings", object{"date": "2026-03-01", "value": 1600})
	c.wantCode(400, "date_in_future", "POST", m+"/readings", object{"date": "2026-04-01", "value": 1600})
	c.wantCode(400, "invalid", "POST", m+"/readings", object{"date": "2026-03-02"})
	c.wantCode(409, "lower_than_previous", "POST", m+"/readings", object{"date": "2026-03-10", "value": 5})
	c.wantCode(409, "higher_than_next", "POST", m+"/readings", object{"date": "2026-02-10", "value": 1600})
	c.want(201, "POST", m+"/readings", object{"date": "2026-03-10", "value": 5, "confirm": true})

	// Exchange: the old meter ends at 1600 and the new one starts at 2.
	list := c.want(200, "GET", m+"/readings", nil).([]any)
	id := list[0].(object)["id"]
	c.want(200, "PUT", fmt.Sprintf("/api/v1/readings/%.0f", id), object{"date": "2026-03-10", "value": 1600, "new_start": 2})
	if p := c.reading(m, "2026-03-15", 12)["period"].(object); p["consumption"] != 10.0 {
		t.Errorf("after the exchange: %v", p)
	}
	c.want(204, "DELETE", fmt.Sprintf("/api/v1/readings/%.0f", id), nil)
	c.want(404, "DELETE", fmt.Sprintf("/api/v1/readings/%.0f", id), nil)
	c.want(404, "GET", "/api/v1/meters/999", nil)
	c.want(404, "GET", "/api/v1/meters/abc", nil)
}

func TestImport(t *testing.T) {
	c := newApp(t).admin()
	m := c.meter()
	c.reading(m, "2026-01-01", 1000)
	path := m + "/readings/import"
	row := func(date string, value float64) object { return object{"date": date, "value": value} }

	c.wantCode(400, "invalid", "POST", path, object{"readings": []object{}})
	c.wantCode(400, "invalid", "POST", path, object{"readings": []object{row("2025-01-01", 1), row("2025-01-01", 2)}})
	c.wantCode(400, "date_in_future", "POST", path, object{"readings": []object{row("2027-01-01", 1)}})
	// The last value does not fit the stored reading, so none is stored.
	c.wantCode(409, "lower_than_previous", "POST", path, object{"readings": []object{row("2025-11-01", 800), row("2025-12-01", 1100)}})
	if n := len(c.want(200, "GET", m+"/readings", nil).([]any)); n != 1 {
		t.Fatalf("%d readings after a refused import", n)
	}

	exchange := object{"date": "2025-11-01", "value": 9000.25, "new_start": 700, "note": " new meter "}
	in := object{"readings": []object{row("2026-01-01", 5), row("2025-12-01", 900), exchange}}
	if got := c.want(200, "POST", path, in).(object); got["imported"] != 2.0 || got["skipped"] != 1.0 {
		t.Errorf("import: %v", got)
	}
	if got := c.want(200, "POST", path, in).(object); got["imported"] != 0.0 || got["skipped"] != 3.0 {
		t.Errorf("again: %v", got)
	}
	list := c.want(200, "GET", m+"/readings", nil).([]any)
	first := list[2].(object)
	if len(list) != 3 || list[0].(object)["value"] != 1000.0 || first["value"] != 9000.25 || first["new_start"] != 700.0 || first["note"] != "new meter" {
		t.Errorf("readings: %v", list)
	}
	c.want(200, "POST", path, object{"readings": []object{row("2026-02-01", 3)}, "confirm": true})
	c.want(404, "POST", "/api/v1/meters/999/readings/import", in)
}

func TestHighConsumption(t *testing.T) {
	c := newApp(t).admin()
	m := c.meter()
	if got := c.want(200, "GET", m, nil).(object); got["warn_pct"] != 50.0 {
		t.Errorf("default: %v", got["warn_pct"])
	}
	c.reading(m, "2025-02-01", 0)
	c.reading(m, "2025-03-01", 280)
	c.reading(m, "2025-12-01", 3000)
	c.reading(m, "2026-01-01", 3310)
	c.reading(m, "2026-02-01", 3620)

	// Twice as much as last February.
	high := object{"date": "2026-03-01", "value": 4180, "warn_high": true}
	c.wantCode(409, "high_consumption", "POST", m+"/readings", high)
	details := c.want(409, "POST", m+"/readings", high).(object)["error"].(object)["details"].(object)
	if details["consumption"] != 560.0 || details["usual"] != 280.0 {
		t.Errorf("details: %v", details)
	}
	// Without the question it is stored, but marked.
	r := c.reading(m, "2026-03-01", 4180)
	if p := r["period"].(object); p["high"] != true || p["last_year"] != 280.0 || p["last_year_change"] != 280.0 || p["last_year_change_pct"] != 100.0 {
		t.Errorf("period: %v", p)
	}
	c.wantCode(409, "date_taken", "POST", m+"/readings", high)
	id := fmt.Sprintf("/api/v1/readings/%.0f", r["id"])
	c.wantCode(409, "high_consumption", "PUT", id, high)
	high["confirm"] = true
	c.want(200, "PUT", id, high)

	meter := object{"name": "Strom Haus", "kind": "electricity", "unit": "kWh", "interval": "monthly", "warn_pct": 0}
	latest := func() any {
		recent := c.want(200, "PUT", m, meter).(object)["recent"].([]any)
		return recent[len(recent)-1].(object)["high"]
	}
	if latest() != false {
		t.Error("the warning is off")
	}
	delete(meter, "warn_pct")
	if got := c.want(200, "PUT", m, meter).(object); got["warn_pct"] != 0.0 {
		t.Errorf("a client that does not know the setting changed it: %v", got["warn_pct"])
	}
	meter["warn_pct"] = -1
	c.wantCode(400, "invalid", "PUT", m, meter)
}

func (c *client) upload(reading object, data []byte) (int, object) {
	c.t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	part, _ := mw.CreateFormFile("photo", "x.png")
	part.Write(data)
	mw.Close()
	status, _, body := c.send("POST", fmt.Sprintf("/api/v1/readings/%.0f/photos", reading["id"]), &b, map[string]string{"Content-Type": mw.FormDataContentType()})
	var out object
	json.Unmarshal(body, &out)
	return status, out
}

func TestPhotos(t *testing.T) {
	a := newApp(t)
	c := a.admin()
	m := c.meter()
	r := c.reading(m, "2026-03-01", 1)
	var img bytes.Buffer
	png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 600, 300)))

	if status, out := c.upload(r, []byte("no image")); status != 415 {
		t.Errorf("text as photo: %d %v", status, out)
	}
	var path string
	for i := range photosPerReading {
		status, out := c.upload(r, img.Bytes())
		if status != 201 {
			t.Fatalf("upload %d: %d %v", i, status, out)
		}
		path = fmt.Sprintf("/api/v1/photos/%.0f", out["id"])
	}
	if status, _ := c.upload(r, img.Bytes()); status != 409 {
		t.Errorf("too many photos: %d", status)
	}
	status, h, full := c.send("GET", path, nil, nil)
	_, _, thumb := c.send("GET", path+"?size=thumb", nil, nil)
	if status != 200 || h.Get("Content-Type") != "image/jpeg" || len(thumb) == 0 || len(thumb) >= len(full) {
		t.Errorf("download: %d, %v, %d and %d bytes", status, h, len(full), len(thumb))
	}
	a.client().want(401, "GET", path, nil)

	files := func() int {
		list, err := os.ReadDir(a.server.photos.dir)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	if n := files(); n != 2*photosPerReading {
		t.Errorf("%d files", n)
	}
	c.want(204, "DELETE", path, nil)
	c.want(404, "GET", path, nil)
	c.want(204, "DELETE", m, nil)
	if n := files(); n != 0 {
		t.Errorf("%d files left after deleting the meter", n)
	}
}

func TestReportsAndExports(t *testing.T) {
	c := newApp(t).admin()
	m := c.meter()
	c.reading(m, "2024-01-01", 0)
	c.reading(m, "2025-01-01", 3000)
	c.reading(m, "2026-01-01", 5700)
	report := c.want(200, "GET", "/api/v1/reports/yearly?year=2025", nil).([]any)
	years := report[0].(object)["years"].([]any)
	if y := years[0].(object); len(years) != 1 || y["consumption"] != 2700.0 || y["change_pct"] != -10.0 {
		t.Errorf("report: %v", report)
	}
	c.want(400, "GET", "/api/v1/reports/yearly?year=abc", nil)

	_, h, data := c.send("GET", "/api/v1/export/yearly.csv?year=2025&lang=de", nil, nil)
	if !strings.Contains(string(data), "Strom Haus;Strom;;kWh;2025;2700;7,3973;-300;-10;365;vollständig") {
		t.Errorf("yearly csv: %s", data)
	}
	if h.Get("Content-Disposition") != `attachment; filename="jahresbericht_2025.csv"` {
		t.Errorf("header: %v", h)
	}
	_, _, data = c.send("GET", "/api/v1/export/readings.csv?from=2025-06-01&lang=en", nil, nil)
	if lines := strings.Count(string(data), "\n"); lines != 2 || !strings.Contains(string(data), "2026-01-01,5700,,2700,365") {
		t.Errorf("readings csv: %s", data)
	}
	for _, p := range []string{"readings.pdf", "yearly.pdf", "readings.pdf?from=2020-01-01&to=2020-02-01"} {
		status, h, data := c.send("GET", "/api/v1/export/"+p, nil, nil)
		if status != 200 || h.Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(data, []byte("%PDF")) {
			t.Errorf("%s: %d %v", p, status, h)
		}
	}
	c.want(400, "GET", "/api/v1/export/readings.csv?from=2026-01-01&to=2025-01-01", nil)
}

func TestCrossSiteRequestsAreRejected(t *testing.T) {
	c := newApp(t).admin()
	body := `{"name":"x","kind":"gas","unit":"m³","interval":"monthly"}`
	for _, h := range []map[string]string{{"Sec-Fetch-Site": "cross-site"}, {"Origin": "https://evil.example"}} {
		if status, _, data := c.send("POST", "/api/v1/meters", strings.NewReader(body), h); status != 403 {
			t.Errorf("%v: %d %s", h, status, data)
		}
	}
	if status, _, _ := c.send("POST", "/api/v1/meters", strings.NewReader(body), map[string]string{"Origin": c.url}); status != 201 {
		t.Errorf("same origin: %d", status)
	}
}

func TestWebInterface(t *testing.T) {
	c := newApp(t).client()
	if status, h, data := c.send("GET", "/", nil, nil); status != 200 || !strings.Contains(string(data), "app") || h.Get("Content-Security-Policy") == "" {
		t.Errorf("index: %d %s", status, data)
	}
	if _, h, _ := c.send("GET", "/assets/app.js", nil, nil); !strings.Contains(h.Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %v", h)
	}
	for _, p := range []string{"/nope", "/assets/", "/api/nope"} {
		if status, _, _ := c.send("GET", p, nil, nil); status != 404 {
			t.Errorf("%s: %d", p, status)
		}
	}
}

func TestOpenAPIListsEveryRoute(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(openAPISpec, &doc); err != nil {
		t.Fatal(err)
	}
	documented := 0
	for _, methods := range doc.Paths {
		for name := range methods {
			if name != "parameters" {
				documented++
			}
		}
	}
	routes := (&Server{}).routes()
	for _, rt := range routes {
		op, ok := doc.Paths[rt.path][strings.ToLower(rt.method)].(map[string]any)
		if !ok {
			t.Errorf("%s %s is not documented", rt.method, rt.path)
			continue
		}
		want := map[access]string{public: "public", session: "account", admin: "admin", data: "data"}[rt.access]
		if tag := op["tags"].([]any)[0]; tag != want {
			t.Errorf("%s %s has the tag %v, want %s", rt.method, rt.path, tag, want)
		}
	}
	if documented != len(routes) {
		t.Errorf("%d operations are documented, but there are %d routes", documented, len(routes))
	}
}

// provider is a minimal OpenID Connect server that signs in whoever is set in
// claims.
type provider struct {
	*httptest.Server
	claims object
	nonce  string
}

func newProvider(t *testing.T) *provider {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "k"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &provider{}
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		reply(w, object{"issuer": p.URL, "authorization_endpoint": p.URL + "/authorize", "token_endpoint": p.URL + "/token",
			"jwks_uri": p.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		reply(w, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code_challenge") == "" {
			t.Error("PKCE is missing")
		}
		p.nonce = q.Get("nonce")
		http.Redirect(w, r, q.Get("redirect_uri")+"?code=abc&state="+url.QueryEscape(q.Get("state")), http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		claims := object{"iss": p.URL, "aud": "client", "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(), "nonce": p.nonce}
		for k, v := range p.claims {
			claims[k] = v
		}
		token, err := jwt.Signed(signer).Claims(claims).Serialize()
		if err != nil {
			t.Error(err)
		}
		reply(w, object{"access_token": "x", "token_type": "Bearer", "id_token": token})
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	return p
}

func TestSSO(t *testing.T) {
	a := newApp(t)
	admin := a.admin()
	idp := newProvider(t)
	admin.want(201, "POST", "/api/v1/users", object{"username": "alex", "email": "alex@example.org", "role": "user"})
	admin.want(404, "GET", "/api/v1/auth/sso/start", nil)
	settings := object{"enabled": true, "label": "Haus", "issuer": idp.URL, "client_id": "client", "client_secret": "top secret"}
	admin.wantCode(400, "sso_unreachable", "PUT", "/api/v1/settings/sso", object{"enabled": true, "issuer": a.url, "client_id": "x"})
	got := admin.want(200, "PUT", "/api/v1/settings/sso", settings).(object)
	if got["has_secret"] != true || got["client_secret"] != nil || got["callback_url"] != a.url+ssoCallbackPath {
		t.Errorf("settings: %v", got)
	}

	// login follows all redirects and returns the username or the error code.
	login := func(claims object) string {
		t.Helper()
		idp.claims = claims
		c := a.client()
		var last *url.URL
		c.http.CheckRedirect = func(r *http.Request, _ []*http.Request) error { last = r.URL; return nil }
		c.send("GET", "/api/v1/auth/sso/start", nil, nil)
		if _, code, ok := strings.Cut(last.Fragment, "error="); ok {
			return code
		}
		return c.want(200, "GET", "/api/v1/me", nil).(object)["username"].(string)
	}
	for _, step := range []struct {
		name   string
		claims object
		want   string
	}{
		{"unknown person", object{"sub": "9", "email": "eve@example.org", "email_verified": true}, "sso_no_account"},
		{"unverified address", object{"sub": "1", "email": "alex@example.org", "email_verified": false}, "sso_no_account"},
		{"verified address", object{"sub": "1", "email": "Alex@example.org", "email_verified": true}, "alex"},
		{"linked, address changed", object{"sub": "1", "email": "new@example.org"}, "alex"},
		{"second person, same address", object{"sub": "2", "email": "alex@example.org", "email_verified": true}, "sso_no_account"},
		{"replayed nonce", object{"sub": "1", "nonce": "old"}, "sso_failed"},
		{"other audience", object{"sub": "1", "aud": "other"}, "sso_failed"},
	} {
		if got := login(step.claims); got != step.want {
			t.Errorf("%s: got %s, want %s", step.name, got, step.want)
		}
	}

	settings["auto_create"] = true
	settings["client_secret"] = "" // keeps the old one
	admin.want(200, "PUT", "/api/v1/settings/sso", settings)
	if got := login(object{"sub": "3", "preferred_username": "kim", "name": "Kim"}); got != "kim" {
		t.Errorf("auto create: %s", got)
	}
	if got := login(object{"sub": "4", "preferred_username": "robin"}); got != "sso_failed" {
		t.Errorf("an existing username must not be taken over: %s", got)
	}

	// A callback without the cookie of this browser is refused.
	c := a.client()
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if _, h, _ := c.send("GET", ssoCallbackPath+"?code=abc&state=x", nil, nil); h.Get("Location") != "/#/login?error=sso_expired" {
		t.Errorf("location: %s", h.Get("Location"))
	}
}
