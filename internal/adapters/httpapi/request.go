package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"planningpoker/internal/app"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("unexpected trailing data")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) writeAppError(w http.ResponseWriter, err error) {
	var appErr *app.Error
	if errors.As(err, &appErr) {
		if appErr.Cause != nil {
			log.Printf("%s: %v", appErr.Msg, appErr.Cause)
		}
		writeErr(w, statusFor(appErr.Kind), appErr.Msg)
		return
	}
	log.Printf("unhandled error: %v", err)
	writeErr(w, http.StatusInternalServerError, "internal server error")
}

func statusFor(kind app.Kind) int {
	switch kind {
	case app.KindInvalid:
		return http.StatusBadRequest
	case app.KindNotFound:
		return http.StatusNotFound
	case app.KindForbidden:
		return http.StatusForbidden
	case app.KindConflict:
		return http.StatusConflict
	case app.KindTooMany:
		return http.StatusTooManyRequests
	case app.KindCapacity:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
