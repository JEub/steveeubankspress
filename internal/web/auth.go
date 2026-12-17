package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/JEub/steveeubankspress/internal/store"
)

const (
	sessionCookieName = "steveeubankspress_session"
	sessionTTL        = 7 * 24 * time.Hour
)

type contextKey int

const (
	ctxUserKey contextKey = iota
	ctxSessionTokenKey
)

func userFromContext(ctx context.Context) (store.User, bool) {
	u, ok := ctx.Value(ctxUserKey).(store.User)
	return u, ok
}

func sessionTokenFromContext(ctx context.Context) string {
	tok, _ := ctx.Value(ctxSessionTokenKey).(string)
	return tok
}

func (s *Server) csrfToken(sessionToken string) string {
	mac := hmac.New(sha256.New, s.csrfSecret)
	mac.Write([]byte(sessionToken))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Server) validCSRF(r *http.Request, sessionToken string) bool {
	if sessionToken == "" {
		return false
	}
	got := r.FormValue("csrf_token")
	want := s.csrfToken(sessionToken)
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// requireAuth ensures every admin endpoint is behind an active user session
// and verifies CSRF tokens on state-changing requests.
func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || strings.TrimSpace(cookie.Value) == "" {
			s.denyUnauthenticated(w, r)
			return
		}

		user, err := s.store.GetSessionUser(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, store.ErrUnauthorized) {
				s.clearSessionCookie(w, r)
				s.denyUnauthenticated(w, r)
				return
			}
			s.fail(w, r, err)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !s.validCSRF(r, cookie.Value) {
				http.Error(w, "Invalid or missing CSRF token.", http.StatusForbidden)
				return
			}
		}

		ctx := context.WithValue(r.Context(), ctxUserKey, user)
		ctx = context.WithValue(ctx, ctxSessionTokenKey, cookie.Value)
		next(w, r.WithContext(ctx))
	}
}

// requireSuperuser restricts user-management endpoints to superusers.
func (s *Server) requireSuperuser(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		u, ok := userFromContext(r.Context())
		if !ok || !u.IsSuperuser {
			http.Error(w, "Forbidden.", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

func (s *Server) denyUnauthenticated(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		target := "/admin/login"
		if r.URL.Path != "" && r.URL.Path != "/admin/login" {
			nextPath := r.URL.RequestURI()
			target += "?next=" + url.QueryEscape(nextPath)
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	}
	http.Error(w, "Authentication required.", http.StatusUnauthorized)
}

func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, rawToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    rawToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   -1,
	})
}

func isHTTPSRequest(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// safeNext prevents open redirects after login by allowing only local /admin paths.
func safeNext(next string) string {
	next = strings.TrimSpace(next)
	if next == "" || !strings.HasPrefix(next, "/admin") || strings.HasPrefix(next, "//") {
		return "/admin"
	}
	return next
}
