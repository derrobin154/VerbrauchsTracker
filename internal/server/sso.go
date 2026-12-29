package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/derrobin154/VerbrauchsTracker/internal/auth"
)

const (
	ssoCookie       = "vt_sso"
	ssoCallbackPath = "/api/v1/auth/sso/callback"
)

type ssoSettings struct {
	Enabled      bool   `json:"enabled"`
	Label        string `json:"label"`
	Issuer       string `json:"issuer"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	// AutoCreate adds unknown people as normal users on their first login.
	AutoCreate bool `json:"auto_create"`
	// TrustEmail links accounts by email even if the provider does not mark
	// the address as verified.
	TrustEmail bool `json:"trust_email"`
}

// ssoCache keeps the discovered provider, which changes only with the issuer.
type ssoCache struct {
	mu       sync.Mutex
	issuer   string
	provider *oidc.Provider
}

func (c *ssoCache) get(issuer string) (*oidc.Provider, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.provider != nil && c.issuer == issuer {
		return c.provider, nil
	}
	// The provider keeps this context to refresh its keys later on, so it must
	// not be tied to a request.
	p, err := oidc.NewProvider(oidc.ClientContext(context.Background(), ssoClient), issuer)
	if err != nil {
		return nil, err
	}
	c.issuer, c.provider = issuer, p
	return p, nil
}

var ssoClient = &http.Client{Timeout: 10 * time.Second}

func (s *Server) loadSSO(ctx context.Context) (ssoSettings, error) {
	var out ssoSettings
	var raw []byte
	err := s.db.QueryRow(ctx, `SELECT value FROM settings WHERE key = 'sso'`).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

func (s *Server) writeSSOSettings(w http.ResponseWriter, r *http.Request, v ssoSettings) error {
	return writeJSON(w, http.StatusOK, map[string]any{
		"enabled": v.Enabled, "label": v.Label, "issuer": v.Issuer, "client_id": v.ClientID,
		"has_secret": v.ClientSecret != "", "auto_create": v.AutoCreate, "trust_email": v.TrustEmail,
		"callback_url": s.publicURL(r) + ssoCallbackPath,
	})
}

func (s *Server) getSSOSettings(w http.ResponseWriter, r *http.Request) error {
	v, err := s.loadSSO(r.Context())
	if err != nil {
		return err
	}
	return s.writeSSOSettings(w, r, v)
}

func (s *Server) putSSOSettings(w http.ResponseWriter, r *http.Request) error {
	var in ssoSettings
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	for _, f := range []struct {
		v     *string
		name  string
		limit int
	}{{&in.Label, "label", 40}, {&in.Issuer, "issuer", 500}, {&in.ClientID, "client_id", 300}, {&in.ClientSecret, "client_secret", 1000}} {
		if err := checkText(f.v, f.name, f.limit, false); err != nil {
			return err
		}
	}
	old, err := s.loadSSO(r.Context())
	if err != nil {
		return err
	}
	if in.ClientSecret == "" {
		in.ClientSecret = old.ClientSecret
	}
	if in.Enabled {
		if u, err := url.Parse(in.Issuer); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return invalid("The issuer must be a complete URL.")
		}
		if in.ClientID == "" {
			return invalid("client_id is required.")
		}
		if _, err := s.sso.get(in.Issuer); err != nil {
			return apiError{Status: http.StatusBadRequest, Code: "sso_unreachable", Message: "The provider could not be loaded: " + err.Error()}
		}
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO settings (key, value) VALUES ('sso', $1)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value`, raw); err != nil {
		return err
	}
	return s.writeSSOSettings(w, r, in)
}

func (s *Server) oauth(r *http.Request, v ssoSettings, p *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID: v.ClientID, ClientSecret: v.ClientSecret, Endpoint: p.Endpoint(),
		RedirectURL: s.publicURL(r) + ssoCallbackPath,
		Scopes:      []string{oidc.ScopeOpenID, "profile", "email"},
	}
}

func ssoFailed(w http.ResponseWriter, r *http.Request, code string) error {
	http.Redirect(w, r, "/#/login?error="+code, http.StatusFound)
	return nil
}

func (s *Server) ssoStart(w http.ResponseWriter, r *http.Request) error {
	v, err := s.loadSSO(r.Context())
	if err != nil {
		return err
	}
	if !v.Enabled {
		return errNotFound
	}
	p, err := s.sso.get(v.Issuer)
	if err != nil {
		slog.Error("SSO provider not reachable", "error", err)
		return ssoFailed(w, r, "sso_unreachable")
	}
	state, nonce, verifier := auth.Token(), auth.Token(), oauth2.GenerateVerifier()
	http.SetCookie(w, s.cookie(r, ssoCookie, state+"."+nonce+"."+verifier, 10*time.Minute))
	http.Redirect(w, r, s.oauth(r, v, p).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)
	return nil
}

type ssoClaims struct {
	Subject           string `json:"sub"`
	Nonce             string `json:"nonce"`
	Email             string `json:"email"`
	EmailVerified     any    `json:"email_verified"` // some providers send a string
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
}

func (c ssoClaims) verified() bool { return c.EmailVerified == true || c.EmailVerified == "true" }

func (s *Server) ssoCallback(w http.ResponseWriter, r *http.Request) error {
	v, err := s.loadSSO(r.Context())
	if err != nil {
		return err
	}
	if !v.Enabled {
		return errNotFound
	}
	c, err := r.Cookie(ssoCookie)
	http.SetCookie(w, s.cookie(r, ssoCookie, "", 0))
	if err != nil {
		return ssoFailed(w, r, "sso_expired")
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 3 || parts[0] == "" || r.URL.Query().Get("state") != parts[0] {
		return ssoFailed(w, r, "sso_expired")
	}
	claims, err := s.ssoExchange(r, v, parts[1], parts[2])
	if err != nil {
		slog.Warn("SSO login failed", "error", err)
		return ssoFailed(w, r, "sso_failed")
	}
	id, err := s.ssoUser(r.Context(), v, claims)
	if errors.Is(err, pgx.ErrNoRows) {
		slog.Info("SSO login without a matching account", "subject", claims.Subject, "email_verified", claims.verified())
		return ssoFailed(w, r, "sso_no_account")
	}
	if err != nil {
		slog.Error("SSO login failed", "error", err)
		return ssoFailed(w, r, "sso_failed")
	}
	if err := s.startSession(w, r, id); err != nil {
		return err
	}
	http.Redirect(w, r, "/", http.StatusFound)
	return nil
}

// ssoExchange trades the code for a verified set of claims.
func (s *Server) ssoExchange(r *http.Request, v ssoSettings, nonce, verifier string) (ssoClaims, error) {
	var claims ssoClaims
	if e := r.URL.Query().Get("error"); e != "" {
		return claims, errors.New("provider answered " + e)
	}
	p, err := s.sso.get(v.Issuer)
	if err != nil {
		return claims, err
	}
	ctx := oidc.ClientContext(r.Context(), ssoClient)
	token, err := s.oauth(r, v, p).Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		return claims, err
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return claims, errors.New("the provider sent no ID token")
	}
	idToken, err := p.Verifier(&oidc.Config{ClientID: v.ClientID}).Verify(ctx, raw)
	if err != nil {
		return claims, err
	}
	if err := idToken.Claims(&claims); err != nil {
		return claims, err
	}
	if claims.Nonce != nonce {
		return claims, errors.New("nonce mismatch")
	}
	if claims.Email == "" && p.UserInfoEndpoint() != "" {
		info, err := p.UserInfo(ctx, oauth2.StaticTokenSource(token))
		if err != nil {
			return claims, err
		}
		if info.Subject != claims.Subject {
			return claims, errors.New("user info belongs to another subject")
		}
		if err := info.Claims(&claims); err != nil {
			return claims, err
		}
	}
	return claims, nil
}

// ssoUser finds the account for a login: by an earlier link, then by email,
// then by creating one if the settings allow it.
func (s *Server) ssoUser(ctx context.Context, v ssoSettings, c ssoClaims) (int64, error) {
	var id int64
	var active bool
	err := s.db.QueryRow(ctx, `SELECT id, active FROM users WHERE oidc_issuer = $1 AND oidc_subject = $2`,
		v.Issuer, c.Subject).Scan(&id, &active)
	if err == nil && !active {
		return 0, pgx.ErrNoRows
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	if c.Email != "" && (c.verified() || v.TrustEmail) {
		// An account that is already linked to someone at this provider is
		// never taken over by a second person with the same address.
		err = s.db.QueryRow(ctx, `UPDATE users SET oidc_issuer = $1, oidc_subject = $2
			WHERE lower(email) = lower($3) AND active AND oidc_issuer IS DISTINCT FROM $1 RETURNING id`,
			v.Issuer, c.Subject, c.Email).Scan(&id)
		if !errors.Is(err, pgx.ErrNoRows) {
			return id, err
		}
	}
	if !v.AutoCreate {
		return 0, pgx.ErrNoRows
	}
	in := userInput{Username: c.PreferredUsername, DisplayName: c.Name, Role: "user"}
	if in.Username == "" {
		in.Username, _, _ = strings.Cut(c.Email, "@")
	}
	if c.verified() || v.TrustEmail {
		in.Email = c.Email
	}
	if err := in.validate(); err != nil {
		return 0, err
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		u, err := insertUser(ctx, tx, in, "")
		if err != nil {
			return err
		}
		id = u.ID
		_, err = tx.Exec(ctx, `UPDATE users SET oidc_issuer = $2, oidc_subject = $3 WHERE id = $1`, id, v.Issuer, c.Subject)
		return err
	})
	return id, err
}
