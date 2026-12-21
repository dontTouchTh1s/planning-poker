package httpapi

import (
	"net/http"
	"net/url"
	"strings"

	qrcode "github.com/skip2/go-qrcode"

	"planningpoker/internal/domain"
)

func (s *Server) handleRoomQR(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !domain.ValidRoomID(id) || !s.svc.Exists(id) {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	base := strings.TrimSpace(r.URL.Query().Get("base"))
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	if len(base) > 220 {
		writeErr(w, http.StatusBadRequest, "invalid share URL")
		return
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		writeErr(w, http.StatusBadRequest, "invalid share URL")
		return
	}
	link := strings.TrimRight(base, "/") + "/" + id
	png, err := qrcode.Encode(link, qrcode.Medium, 320)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not build the QR code")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}
