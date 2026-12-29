package server

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/derrobin154/VerbrauchsTracker/internal/auth"
)

const (
	sessionCookie   = "vt_session"
	sessionLifetime = 30 * 24 * time.Hour
	apiKeyPrefix    = "vt_"
	minPassword     = 10
	maxPassword     = 200
)

type user struct {
	ID          int64      `json:"id"`
	Username    string     `json:"username"`
	DisplayName string     `json:"display_name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Active      bool       `json:"active"`
	HasPassword bool       `json:"has_password"`
	SSOLinked   bool       `json:"sso_linked"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

const userColumns = `u.id, u.username, u.display_name, u.email, u.role, u.active,
	u.password_hash <> '', u.oidc_subject IS NOT NULL, u.created_at, u.last_login_at`

func (u *user) fields() []any {
	return []any{&u.ID, &u.Username, &u.DisplayName, &u.Email, &u.Role, &u.Active,
		&u.HasPassword, &u.SSOLinked, &u.CreatedAt, &u.LastLoginAt}
}

func scanUser(row pgx.Row) (*user, error) {
	var u user
	if err := row.Scan(u.fields()...); err != nil {
		return nil, err
	}
	return &u, nil
}

// principal is the authenticated caller of a request.
type principal struct {
	user *user
	// keyScope is "read" or "write" for API keys and empty for sessions.
	keyScope string
	// session identifies the browser session, nil for API keys.
	session []byte
}

type principalKey struct{}

func caller(r *http.Request) *principal {
	return r.Context().Value(principalKey{}).(*principal)
}

func (s *Server) authenticate(r *http.Request) (*principal, error) {
	key := r.Header.Get("X-API-Key")
	if h := r.Header.Get("Authorization"); key == "" && h != "" {
		scheme, token, _ := strings.Cut(h, " ")
		if !strings.EqualFold(scheme, "Bearer") {
			return nil, errUnauthorized
		}
		key = strings.TrimSpace(token)
	}
	p := &principal{user: &user{}}
	var err error
	if key != "" {
		var id int64
		err = s.db.QueryRow(r.Context(), `SELECT k.id, k.scope, `+userColumns+`
			FROM api_keys k JOIN users u ON u.id = k.user_id
			WHERE k.key_hash = $1 AND u.active AND (k.expires_at IS NULL OR k.expires_at > now())`,
			auth.HashToken(key)).Scan(append([]any{&id, &p.keyScope}, p.user.fields()...)...)
		if err == nil {
			// Once a minute is precise enough and avoids a write per request.
			_, err = s.db.Exec(r.Context(), `UPDATE api_keys SET last_used_at = now()
				WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute')`, id)
		}
	} else {
		c, cookieErr := r.Cookie(sessionCookie)
		if cookieErr != nil {
			return nil, errUnauthorized
		}
		p.session = auth.HashToken(c.Value)
		err = s.db.QueryRow(r.Context(), `SELECT `+userColumns+`
			FROM sessions s JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = $1 AND s.expires_at > now() AND u.active`, p.session).Scan(p.user.fields()...)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errUnauthorized
	}
	return p, err
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token := auth.Token()
	if _, err := s.db.Exec(r.Context(), `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		auth.HashToken(token), userID, time.Now().Add(sessionLifetime)); err != nil {
		return err
	}
	if _, err := s.db.Exec(r.Context(), `UPDATE users SET last_login_at = now() WHERE id = $1`, userID); err != nil {
		return err
	}
	http.SetCookie(w, s.cookie(r, sessionCookie, token, sessionLifetime))
	return nil
}

func (s *Server) cookie(r *http.Request, name, value string, lifetime time.Duration) *http.Cookie {
	c := &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.isHTTPS(r), MaxAge: int(lifetime.Seconds())}
	if lifetime <= 0 {
		c.MaxAge = -1
	}
	return c
}

type userInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Active      *bool  `json:"active"`
	// Password is optional: without one a new user can only sign in with SSO,
	// and an existing user keeps the current password.
	Password string `json:"password"`
}

var usernamePattern = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._@-]{0,63}$`)

func (in *userInput) validate() error {
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.TrimSpace(in.Email)
	if !usernamePattern.MatchString(in.Username) {
		return invalid("The username may contain letters, digits and . _ @ - and up to 64 characters.")
	}
	if err := checkText(&in.DisplayName, "display_name", 100, false); err != nil {
		return err
	}
	if in.Email != "" {
		if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email || len(in.Email) > 254 {
			return invalid("The email address is not valid.")
		}
	}
	if in.Role != "admin" && in.Role != "user" {
		return invalid("role must be admin or user.")
	}
	if in.Password != "" {
		return checkPassword(in.Password)
	}
	return nil
}

func checkPassword(p string) error {
	if n := utf8.RuneCountInString(p); n < minPassword || len(p) > maxPassword {
		return apiError{Status: http.StatusBadRequest, Code: "weak_password", Message: "The password must have between 10 and 200 characters."}
	}
	return nil
}

// checkText trims a text field and limits its length.
func checkText(v *string, field string, limit int, required bool) error {
	*v = strings.TrimSpace(*v)
	if required && *v == "" {
		return invalid(field + " is required.")
	}
	if utf8.RuneCountInString(*v) > limit || strings.ContainsRune(*v, 0) {
		return invalid(field + " is too long or contains invalid characters.")
	}
	return nil
}

func hashOrEmpty(password string) string {
	if password == "" {
		return ""
	}
	return auth.HashPassword(password)
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func insertUser(ctx context.Context, q querier, in userInput, hash string) (*user, error) {
	active := in.Active == nil || *in.Active
	u, err := scanUser(q.QueryRow(ctx, `INSERT INTO users AS u (username, display_name, email, role, active, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+userColumns,
		in.Username, in.DisplayName, in.Email, in.Role, active, hash))
	return u, userConflict(err)
}

func userConflict(err error) error {
	switch {
	case violates(err, "users_username_key"):
		return conflict("username_taken", "This username is already in use.")
	case violates(err, "users_email_key"):
		return conflict("email_taken", "This email address is already in use.")
	}
	return err
}

const setupLock = 7215542

// setup creates the first administrator and only works while there are no users.
func (s *Server) setup(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	ui := userInput{Username: in.Username, DisplayName: in.DisplayName, Role: "admin", Password: in.Password}
	if err := ui.validate(); err != nil {
		return err
	}
	if err := checkPassword(in.Password); err != nil {
		return err
	}
	hash := auth.HashPassword(in.Password)
	var u *user
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock($1)`, setupLock); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return conflict("already_set_up", "The first administrator already exists.")
		}
		var err error
		u, err = insertUser(r.Context(), tx, ui, hash)
		return err
	})
	if err != nil {
		return err
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, u)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	ip := s.clientIP(r)
	userKey := ip + "|" + strings.ToLower(in.Username)
	if len(in.Password) > maxPassword || len(in.Username) > 256 {
		return invalid("Username or password is too long.")
	}
	if !s.loginByIP.Take(ip) || !s.loginByUser.Take(userKey) {
		w.Header().Set("Retry-After", "300")
		return apiError{Status: http.StatusTooManyRequests, Code: "too_many_attempts", Message: "Too many attempts. Try again in a few minutes."}
	}
	var id int64
	var hash string
	err := s.db.QueryRow(r.Context(), `SELECT id, password_hash FROM users WHERE lower(username) = lower($1) AND active`,
		strings.TrimSpace(in.Username)).Scan(&id, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if !auth.CheckPassword(hash, in.Password) {
		return apiError{Status: http.StatusUnauthorized, Code: "bad_credentials", Message: "Username or password is wrong."}
	}
	s.loginByUser.Reset(userKey)
	s.loginByIP.Forgive(ip)
	if err := s.startSession(w, r, id); err != nil {
		return err
	}
	u, err := scanUser(s.db.QueryRow(r.Context(), `SELECT `+userColumns+` FROM users u WHERE id = $1`, id))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if _, err := s.db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, auth.HashToken(c.Value)); err != nil {
			return err
		}
	}
	http.SetCookie(w, s.cookie(r, sessionCookie, "", 0))
	return noContent(w)
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) error {
	return writeJSON(w, http.StatusOK, caller(r).user)
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		DisplayName string `json:"display_name"`
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := checkText(&in.DisplayName, "display_name", 100, false); err != nil {
		return err
	}
	u, err := scanUser(s.db.QueryRow(r.Context(), `UPDATE users u SET display_name = $2 WHERE id = $1 RETURNING `+userColumns,
		caller(r).user.ID, in.DisplayName))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, u)
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	me := caller(r)
	if err := checkPassword(in.New); err != nil {
		return err
	}
	if len(in.Current) > maxPassword {
		return invalid("The current password is too long.")
	}
	var hash string
	if err := s.db.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id = $1`, me.user.ID).Scan(&hash); err != nil {
		return err
	}
	// Users who only sign in with SSO have no password to confirm, an
	// administrator has to set the first one.
	key := "change|" + me.user.Username
	if !s.loginByUser.Take(key) {
		return apiError{Status: http.StatusTooManyRequests, Code: "too_many_attempts", Message: "Too many attempts. Try again in a few minutes."}
	}
	if !auth.CheckPassword(hash, in.Current) {
		return apiError{Status: http.StatusBadRequest, Code: "bad_credentials", Message: "The current password is wrong."}
	}
	s.loginByUser.Reset(key)
	newHash := auth.HashPassword(in.New)
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE users SET password_hash = $2 WHERE id = $1`, me.user.ID, newHash); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2`, me.user.ID, me.session)
		return err
	})
	if err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.db.Query(r.Context(), `SELECT `+userColumns+` FROM users u ORDER BY lower(username)`)
	if err != nil {
		return err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*user, error) { return scanUser(row) })
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, users)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) error {
	var in userInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := in.validate(); err != nil {
		return err
	}
	u, err := insertUser(r.Context(), s.db, in, hashOrEmpty(in.Password))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, u)
}

var errLastAdmin = conflict("last_admin", "At least one active administrator must remain.")

// checkAdminLeft fails if a change would leave nobody to manage the app. The
// caller must hold the setup lock.
func checkAdminLeft(ctx context.Context, tx pgx.Tx) error {
	var left bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE role = 'admin' AND active)`).Scan(&left); err != nil {
		return err
	}
	if !left {
		return errLastAdmin
	}
	return nil
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in userInput
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := in.validate(); err != nil {
		return err
	}
	hash := hashOrEmpty(in.Password)
	active := in.Active == nil || *in.Active
	var u *user
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock($1)`, setupLock); err != nil {
			return err
		}
		var err error
		u, err = scanUser(tx.QueryRow(r.Context(), `UPDATE users u SET username = $2, display_name = $3, email = $4,
			role = $5, active = $6, password_hash = CASE WHEN $7 = '' THEN password_hash ELSE $7 END
			WHERE id = $1 RETURNING `+userColumns, id, in.Username, in.DisplayName, in.Email, in.Role, active, hash))
		if err != nil {
			return userConflict(err)
		}
		if err := checkAdminLeft(r.Context(), tx); err != nil {
			return err
		}
		if hash != "" || !active {
			_, err = tx.Exec(r.Context(), `DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2`, id, caller(r).session)
		}
		return err
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, u)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock($1)`, setupLock); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `DELETE FROM users WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errNotFound
		}
		return checkAdminLeft(r.Context(), tx)
	})
	if err != nil {
		return err
	}
	return noContent(w)
}

type apiKey struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Scope      string     `json:"scope"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	// Key is only filled in the response that creates it.
	Key string `json:"key,omitempty"`
}

func (s *Server) listAPIKeys(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.db.Query(r.Context(), `SELECT id, name, prefix, scope, created_at, expires_at, last_used_at
		FROM api_keys WHERE user_id = $1 ORDER BY id`, caller(r).user.ID)
	if err != nil {
		return err
	}
	keys, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (apiKey, error) {
		var k apiKey
		err := row.Scan(&k.ID, &k.Name, &k.Prefix, &k.Scope, &k.CreatedAt, &k.ExpiresAt, &k.LastUsedAt)
		return k, err
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, keys)
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name          string `json:"name"`
		Scope         string `json:"scope"`
		ExpiresInDays int    `json:"expires_in_days"` // 0 means never
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := checkText(&in.Name, "name", 100, true); err != nil {
		return err
	}
	if in.Scope != "read" && in.Scope != "write" {
		return invalid("scope must be read or write.")
	}
	if in.ExpiresInDays < 0 || in.ExpiresInDays > 3650 {
		return invalid("expires_in_days must be between 0 and 3650.")
	}
	k := apiKey{Name: in.Name, Scope: in.Scope, Key: apiKeyPrefix + auth.Token()}
	k.Prefix = k.Key[:len(apiKeyPrefix)+6]
	if in.ExpiresInDays > 0 {
		t := time.Now().AddDate(0, 0, in.ExpiresInDays)
		k.ExpiresAt = &t
	}
	if err := s.db.QueryRow(r.Context(), `INSERT INTO api_keys (user_id, name, prefix, key_hash, scope, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`, caller(r).user.ID, k.Name, k.Prefix,
		auth.HashToken(k.Key), k.Scope, k.ExpiresAt).Scan(&k.ID, &k.CreatedAt); err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, k)
}

func (s *Server) deleteAPIKey(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(r.Context(), `DELETE FROM api_keys WHERE id = $1 AND user_id = $2`, id, caller(r).user.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return noContent(w)
}
