package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie   = "kestrel_session"
	sessionTTL      = 30 * 24 * time.Hour
	sessionCacheTTL = time.Minute
	setupLock       = 727275 // advisory lock key for first-run setup
)

// User is a signed-in account.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"isAdmin"`
}

type userKey struct{}

func userFrom(ctx context.Context) *User {
	u, _ := ctx.Value(userKey{}).(*User)
	return u
}

// dummyHash is compared against when a username doesn't exist, so a failed
// login takes as long whether or not the user exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("kestrel-timing-equalizer"), bcrypt.DefaultCost)

// sessionCache keeps recent session lookups in memory, so the many
// thumbnail requests a folder view makes don't each hit the database.
type sessionCache struct {
	mu sync.Mutex
	m  map[string]cachedSession
}

type cachedSession struct {
	user  User
	until time.Time
}

func newSessionCache() *sessionCache { return &sessionCache{m: map[string]cachedSession{}} }

func (c *sessionCache) get(key string) (User, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cs, ok := c.m[key]
	if !ok || time.Now().After(cs.until) {
		delete(c.m, key)
		return User{}, false
	}
	return cs.user, true
}

func (c *sessionCache) put(key string, u User) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) > 10000 {
		clear(c.m)
	}
	c.m[key] = cachedSession{user: u, until: time.Now().Add(sessionCacheTTL)}
}

func (c *sessionCache) drop(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, key)
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// currentUser returns the signed-in user, or nil.
func (s *Server) currentUser(r *http.Request) (*User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return nil, nil
	}
	hash := hashToken(c.Value)
	if u, ok := s.sessions.get(string(hash)); ok {
		return &u, nil
	}
	var u User
	err = s.Pool.QueryRow(r.Context(), `
		SELECT u.id, u.username, u.is_admin
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, hash,
	).Scan(&u.ID, &u.Username, &u.IsAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.sessions.put(string(hash), u)
	return &u, nil
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		if err != nil {
			slog.Error("session lookup", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if u == nil {
			writeError(w, http.StatusUnauthorized, "not signed in")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u := userFrom(r.Context()); u == nil || !u.IsAdmin {
			writeError(w, http.StatusForbidden, "admins only")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireWritable(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Config.ReadOnly {
			writeError(w, http.StatusForbidden, "Kestrel is running in read-only mode")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authStatus(w http.ResponseWriter, r *http.Request) {
	var hasUsers bool
	if err := s.Pool.QueryRow(r.Context(), "SELECT EXISTS (SELECT 1 FROM users)").Scan(&hasUsers); err != nil {
		slog.Error("auth status", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	u, err := s.currentUser(r)
	if err != nil {
		slog.Error("session lookup", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"setupRequired": !hasUsers,
		"user":          u,
		"readOnly":      s.Config.ReadOnly,
		"mlEnabled":     s.ML.Enabled(),
	})
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := decodeJSON(r, &c); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	c.Username = strings.TrimSpace(c.Username)
	switch {
	case c.Username == "" || utf8.RuneCountInString(c.Username) > 64:
		writeError(w, http.StatusBadRequest, "username must be 1 to 64 characters")
		return
	case len(c.Password) < 8:
		writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	case len(c.Password) > 72:
		writeError(w, http.StatusBadRequest, "password must be at most 72 bytes")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	ctx := r.Context()
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", setupLock); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, is_admin)
		SELECT $1::text, $2::text, true
		WHERE NOT EXISTS (SELECT 1 FROM users)
		RETURNING id`, c.Username, string(hash)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusConflict, "setup has already been completed")
		return
	}
	if err != nil {
		slog.Error("create admin", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := s.startSession(w, r, id); err != nil {
		slog.Error("start session", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, User{ID: id, Username: c.Username, IsAdmin: true})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if err := decodeJSON(r, &c); err != nil || c.Username == "" || c.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	var u User
	var hash string
	err := s.Pool.QueryRow(r.Context(),
		"SELECT id, username, is_admin, password_hash FROM users WHERE username = $1",
		strings.TrimSpace(c.Username),
	).Scan(&u.ID, &u.Username, &u.IsAdmin, &hash)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(c.Password))
		writeError(w, http.StatusUnauthorized, "wrong username or password")
		return
	case err != nil:
		slog.Error("login", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "wrong username or password")
		return
	}
	if err := s.startSession(w, r, u.ID); err != nil {
		slog.Error("start session", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		hash := hashToken(c.Value)
		s.sessions.drop(string(hash))
		if _, err := s.Pool.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash = $1", hash); err != nil {
			slog.Error("logout", "err", err)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// startSession creates a session and sets its cookie. Only a hash of the
// token is stored, so a leaked database can't be used to sign in.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := time.Now().Add(sessionTTL)
	ctx := r.Context()
	if _, err := s.Pool.Exec(ctx, "DELETE FROM sessions WHERE expires_at < now()"); err != nil {
		return err
	}
	if _, err := s.Pool.Exec(ctx,
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		hashToken(token), userID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r),
	})
	return nil
}

// isHTTPS reports whether the client connected over HTTPS, directly or
// through a reverse proxy.
func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
