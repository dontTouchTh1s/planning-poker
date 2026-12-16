package httpapi

import (
	"net/http"
	"os"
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

func ensureSession(w http.ResponseWriter, r *http.Request) string {
	if t := sessionToken(r); t != "" {
		http.SetCookie(w, sessionCookie(r, t))
		return t
	}
	t := platform.NewSessionToken()
	http.SetCookie(w, sessionCookie(r, t))
	return t
}

func sessionCookie(r *http.Request, token string) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL / time.Second),
		Secure:   r.TLS != nil || os.Getenv("SECURE_COOKIES") == "1",
	}
}
