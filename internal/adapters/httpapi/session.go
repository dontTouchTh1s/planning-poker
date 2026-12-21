package httpapi

import (
	"crypto/subtle"
	"net/http"
	"time"

	"planningpoker/internal/platform"
)

func sessionToken(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil || !platform.ValidToken(c.Value) {
		return ""
	}
	return c.Value
}

func viewerHash(r *http.Request) string {
	t := sessionToken(r)
	if t == "" {
		return ""
	}
	return hashToken(t)
}

func hashToken(token string) string {
	return platform.HashToken(token)
}

func (s *Server) secure(r *http.Request) bool {
	return s.secureCookies || r.TLS != nil
}

func (s *Server) ensureSession(w http.ResponseWriter, r *http.Request) string {
	if t := sessionToken(r); t != "" {
		http.SetCookie(w, s.sessionCookie(r, t))
		return t
	}
	t := platform.NewSessionToken()
	http.SetCookie(w, s.sessionCookie(r, t))
	return t
}

func (s *Server) sessionCookie(r *http.Request, token string) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL / time.Second),
		Secure:   s.secure(r),
	}
}

// ensureCSRF issues a readable double-submit token cookie when the client does
// not already have one. The token is echoed in the X-CSRF-Token header on
// state-changing requests.
func (s *Server) ensureCSRF(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(csrfCookieName); err == nil && platform.ValidToken(c.Value) {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    platform.NewSessionToken(),
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL / time.Second),
		Secure:   s.secure(r),
	})
}

func (s *Server) validCSRF(r *http.Request) bool {
	c, err := r.Cookie(csrfCookieName)
	if err != nil || !platform.ValidToken(c.Value) {
		return false
	}
	header := r.Header.Get("X-CSRF-Token")
	if !platform.ValidToken(header) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(header)) == 1
}
