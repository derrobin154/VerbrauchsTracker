// Package server implements the HTTP API and serves the web interface.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/derrobin154/VerbrauchsTracker/internal/auth"
	"github.com/derrobin154/VerbrauchsTracker/internal/config"
)

// Server holds the shared state of all handlers.
type Server struct {
	cfg     config.Config
	version string
	db      *pgxpool.Pool
	web     fs.FS
	photos  photoStore
	sso     ssoCache
	mqtt    mqttBridge

	loginByUser *auth.Limiter
	loginByIP   *auth.Limiter

	// now is replaced in tests.
	now func() time.Time
}

// New prepares a server. web holds the built web interface.
func New(cfg config.Config, version string, db *pgxpool.Pool, web fs.FS) (*Server, error) {
	photos, err := newPhotoStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	return &Server{
		cfg: cfg, version: version, db: db, web: web, photos: photos,
		mqtt:        mqttBridge{wake: make(chan struct{}, 1)},
		loginByUser: auth.NewLimiter(5, 5*time.Minute),
		loginByIP:   auth.NewLimiter(30, 5*time.Minute),
		now:         time.Now,
	}, nil
}

// access is what a route demands from the caller.
type access int

const (
	public  access = iota
	session        // signed in through the browser, no API keys
	admin          // like session, but administrators only
	data           // session or API key; keys need write scope to change things
)

type handler func(w http.ResponseWriter, r *http.Request) error

type route struct {
	method, path string
	access       access
	handle       handler
}

func (s *Server) routes() []route {
	return []route{
		{"GET", "/api/v1/health", public, s.health},
		{"GET", "/api/v1/status", public, s.status},
		{"GET", "/api/v1/openapi.yaml", public, s.openAPI},
		{"POST", "/api/v1/setup", public, s.setup},
		{"POST", "/api/v1/auth/login", public, s.login},
		{"POST", "/api/v1/auth/logout", public, s.logout},
		{"GET", "/api/v1/auth/sso/start", public, s.ssoStart},
		{"GET", "/api/v1/auth/sso/callback", public, s.ssoCallback},

		{"GET", "/api/v1/me", data, s.getMe},
		{"PUT", "/api/v1/me", session, s.updateMe},
		{"POST", "/api/v1/me/password", session, s.changePassword},
		{"GET", "/api/v1/api-keys", session, s.listAPIKeys},
		{"POST", "/api/v1/api-keys", session, s.createAPIKey},
		{"DELETE", "/api/v1/api-keys/{id}", session, s.deleteAPIKey},

		{"GET", "/api/v1/users", admin, s.listUsers},
		{"POST", "/api/v1/users", admin, s.createUser},
		{"PUT", "/api/v1/users/{id}", admin, s.updateUser},
		{"DELETE", "/api/v1/users/{id}", admin, s.deleteUser},
		{"GET", "/api/v1/settings/sso", admin, s.getSSOSettings},
		{"PUT", "/api/v1/settings/sso", admin, s.putSSOSettings},
		{"GET", "/api/v1/settings/mqtt", admin, s.getMQTTSettings},
		{"PUT", "/api/v1/settings/mqtt", admin, s.putMQTTSettings},

		{"GET", "/api/v1/meters", data, s.listMeters},
		{"POST", "/api/v1/meters", data, s.createMeter},
		{"GET", "/api/v1/meters/{id}", data, s.getMeter},
		{"PUT", "/api/v1/meters/{id}", data, s.updateMeter},
		{"DELETE", "/api/v1/meters/{id}", data, s.deleteMeter},
		{"GET", "/api/v1/meters/{id}/readings", data, s.listReadings},
		{"POST", "/api/v1/meters/{id}/readings", data, s.createReading},
		{"POST", "/api/v1/meters/{id}/readings/import", data, s.importReadings},
		{"GET", "/api/v1/meters/{id}/years", data, s.meterYears},
		{"PUT", "/api/v1/readings/{id}", data, s.updateReading},
		{"DELETE", "/api/v1/readings/{id}", data, s.deleteReading},
		{"POST", "/api/v1/readings/{id}/photos", data, s.uploadPhoto},
		{"GET", "/api/v1/photos/{id}", data, s.getPhoto},
		{"DELETE", "/api/v1/photos/{id}", data, s.deletePhoto},

		{"GET", "/api/v1/reports/yearly", data, s.yearlyReport},
		{"GET", "/api/v1/export/readings.csv", data, s.exportReadingsCSV},
		{"GET", "/api/v1/export/readings.pdf", data, s.exportReadingsPDF},
		{"GET", "/api/v1/export/yearly.csv", data, s.exportYearlyCSV},
		{"GET", "/api/v1/export/yearly.pdf", data, s.exportYearlyPDF},
	}
}

// Handler returns the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	for _, rt := range s.routes() {
		mux.Handle(rt.method+" "+rt.path, s.wrap(rt))
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, errNotFound)
	})
	mux.Handle("/", s.spa())

	// Rejects state-changing browser requests that come from another site.
	csrf := http.NewCrossOriginProtection()
	if s.cfg.BaseURL != "" {
		if err := csrf.AddTrustedOrigin(s.cfg.BaseURL); err != nil {
			slog.Warn("BASE_URL is not usable as an origin", "error", err)
		}
	}
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, apiError{Status: http.StatusForbidden, Code: "cross_origin", Message: "Request from another site rejected."})
	}))
	return securityHeaders(csrf.Handler(mux))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type apiError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func (e apiError) Error() string { return e.Message }

var (
	errNotFound     = apiError{Status: http.StatusNotFound, Code: "not_found", Message: "Not found."}
	errUnauthorized = apiError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "Sign in or send a valid API key."}
	errForbidden    = apiError{Status: http.StatusForbidden, Code: "forbidden", Message: "Not allowed."}
)

func invalid(message string) error {
	return apiError{Status: http.StatusBadRequest, Code: "invalid", Message: message}
}

func conflict(code, message string) error {
	return apiError{Status: http.StatusConflict, Code: code, Message: message}
}

func (s *Server) wrap(rt route) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if rt.access != public {
			p, err := s.authenticate(r)
			if err == nil {
				err = authorize(p, rt)
			}
			if err != nil {
				writeError(w, r, err)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), principalKey{}, p))
		}
		if err := rt.handle(w, r); err != nil {
			writeError(w, r, err)
			return
		}
		if r.Method != http.MethodGet && rt.access != public {
			s.mqtt.changed()
		}
	})
}

func authorize(p *principal, rt route) error {
	if p.keyScope != "" {
		if rt.access != data {
			return apiError{Status: http.StatusForbidden, Code: "session_required", Message: "API keys cannot be used here."}
		}
		if p.keyScope != "write" && rt.method != http.MethodGet {
			return apiError{Status: http.StatusForbidden, Code: "read_only", Message: "This API key may only read."}
		}
	}
	if rt.access == admin && p.user.Role != "admin" {
		return errForbidden
	}
	return nil
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var e apiError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &e):
	case errors.Is(err, pgx.ErrNoRows):
		e = errNotFound
	case errors.As(err, &tooLarge):
		e = apiError{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: "The request is too large."}
	default:
		if r.Context().Err() == nil {
			slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		}
		e = apiError{Status: http.StatusInternalServerError, Code: "internal", Message: "Something went wrong."}
	}
	writeJSON(w, e.Status, map[string]any{"error": e})
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
	return nil
}

func noContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return err
		}
		return invalid("Invalid JSON: " + strings.TrimPrefix(err.Error(), "json: "))
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errNotFound
	}
	return id, nil
}

// violates reports whether err is a violation of the named constraint.
func violates(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.ConstraintName == constraint
}

// isHTTPS reports whether the browser reached us over an encrypted connection.
func (s *Server) isHTTPS(r *http.Request) bool {
	if r.TLS != nil || s.cfg.TrustProxy && r.Header.Get("X-Forwarded-Proto") == "https" {
		return true
	}
	u, err := url.Parse(s.cfg.BaseURL)
	return err == nil && u.Scheme == "https" && u.Host == r.Host
}

// publicURL is the address under which users reach the app.
func (s *Server) publicURL(r *http.Request) string {
	if s.cfg.BaseURL != "" {
		return s.cfg.BaseURL
	}
	if s.isHTTPS(r) {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		// The last entry was added by the proxy in front of us, everything
		// before it can be forged by the client.
		list := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ip := strings.TrimSpace(list[len(list)-1]); net.ParseIP(ip) != nil {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		return apiError{Status: http.StatusServiceUnavailable, Code: "database", Message: "The database is not reachable."}
	}
	return writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) error {
	var users bool
	if err := s.db.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&users); err != nil {
		return err
	}
	sso, err := s.loadSSO(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{
		"version":        s.version,
		"setup_required": !users,
		"sso":            map[string]any{"enabled": sso.Enabled, "label": sso.Label},
	})
}

// Cleanup removes expired sessions until the context ends.
func (s *Server) Cleanup(ctx context.Context) {
	for {
		if _, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil && ctx.Err() == nil {
			slog.Warn("session cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}
