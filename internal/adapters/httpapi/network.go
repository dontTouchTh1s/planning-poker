package httpapi

import (
	"net"
	"net/http"

	"planningpoker/internal/platform"
)

func (s *Server) handleNetwork(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	_, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	urls := make([]string, 0, 4)
	for _, host := range platform.ShareHosts() {
		urls = append(urls, scheme+"://"+net.JoinHostPort(host, port))
	}
	writeJSON(w, http.StatusOK, map[string]any{"urls": urls})
}
