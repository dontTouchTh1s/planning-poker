package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"planningpoker/internal/app"
	"planningpoker/internal/domain"
)

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		RoomName string `json:"roomName"`
		Topic    string `json:"topic"`
		Deck     string `json:"deck"`
		Passcode string `json:"passcode"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	token := s.ensureSession(w, r)
	res, err := s.svc.CreateRoomWithRecovery(r.Context(), app.CreateRoomInput{
		Name:       req.Name,
		RoomName:   req.RoomName,
		Topic:      req.Topic,
		Deck:       req.Deck,
		Passcode:   req.Passcode,
		ViewerHash: hashToken(token),
	})
	if err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": res.ID, "recoveryCode": res.RecoveryCode})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.State(r.Context(), r.PathValue("id"), viewerHash(r))
	if err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	ip := s.clientIP(r)
	if !s.sseLimiter.acquire(ip) {
		writeErr(w, http.StatusTooManyRequests, "too many open streams")
		return
	}
	defer s.sseLimiter.release(ip)
	s.metrics.addSSE(1)
	defer s.metrics.addSSE(-1)

	sub, err := s.svc.Subscribe(r.PathValue("id"), viewerHash(r))
	if err != nil {
		s.writeAppError(w, err)
		return
	}
	defer sub.Close()

	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	writeEvent := func(seq uint64, data []byte) bool {
		if _, err := fmt.Fprintf(w, "id: %d\ndata: %s\n\n", seq, data); err != nil {
			return false
		}
		flusher.Flush()
		s.metrics.incSSEEvent()
		return true
	}

	lastSeq := sub.InitialSeq
	if !writeEvent(sub.InitialSeq, sub.Initial) {
		return
	}

	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-sub.Done():
			return
		case <-sub.Notify():
			data, seq, ok := sub.Snapshot()
			if !ok {
				return
			}
			if seq == lastSeq {
				continue
			}
			lastSeq = seq
			if !writeEvent(seq, data) {
				return
			}
		case <-ping.C:
			if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Role     string `json:"role"`
		Passcode string `json:"passcode"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	token := s.ensureSession(w, r)
	if err := s.svc.JoinWithPasscode(r.Context(), r.PathValue("id"), hashToken(token), req.Name, req.Role, req.Passcode); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleParticipant(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ParticipantID string   `json:"participantId"`
		Weight        *float64 `json:"weight"`
		Role          *string  `json:"role"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.SetParticipant(r.Context(), r.PathValue("id"), viewerHash(r), req.ParticipantID, req.Weight, req.Role); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleVote(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Value string `json:"value"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Vote(r.Context(), r.PathValue("id"), viewerHash(r), req.Value); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleReveal(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Reveal(r.Context(), r.PathValue("id"), viewerHash(r)); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Reset(r.Context(), r.PathValue("id"), viewerHash(r)); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTopic(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Topic string `json:"topic"`
		Deck  string `json:"deck"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.SetTopic(r.Context(), r.PathValue("id"), viewerHash(r), req.Topic, req.Deck); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Rename(r.Context(), r.PathValue("id"), viewerHash(r), req.Name); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleLeave(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Leave(r.Context(), r.PathValue("id"), viewerHash(r)); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleKick(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ParticipantID string `json:"participantId"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Kick(r.Context(), r.PathValue("id"), viewerHash(r), req.ParticipantID); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ParticipantID string `json:"participantId"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Transfer(r.Context(), r.PathValue("id"), viewerHash(r), req.ParticipantID); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleReclaim(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Reclaim(r.Context(), r.PathValue("id"), viewerHash(r), req.Code); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleLock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Locked *bool `json:"locked"`
	}
	if err := decodeJSON(w, r, &req); err != nil || req.Locked == nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.SetLocked(r.Context(), r.PathValue("id"), viewerHash(r), *req.Locked); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePasscode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Passcode string `json:"passcode"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.SetPasscode(r.Context(), r.PathValue("id"), viewerHash(r), req.Passcode); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.DeleteRoom(r.Context(), r.PathValue("id"), viewerHash(r)); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleExtend(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.Extend(r.Context(), r.PathValue("id"), viewerHash(r)); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleQueue(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Topics []string `json:"topics"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.SetQueue(r.Context(), r.PathValue("id"), viewerHash(r), req.Topics); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleNextTopic(w http.ResponseWriter, r *http.Request) {
	if err := decodeJSON(w, r, &struct{}{}); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.NextTopic(r.Context(), r.PathValue("id"), viewerHash(r)); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTimer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Seconds int `json:"seconds"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := s.svc.SetTimer(r.Context(), r.PathValue("id"), viewerHash(r), req.Seconds); err != nil {
		s.writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch format := r.URL.Query().Get("format"); format {
	case "", "json":
		view, err := s.svc.State(r.Context(), id, viewerHash(r))
		if err != nil {
			s.writeAppError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"roomId": id, "history": view.History})
	case "csv":
		view, err := s.svc.State(r.Context(), id, viewerHash(r))
		if err != nil {
			s.writeAppError(w, err)
			return
		}
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		records := [][]string{{"topic", "deck", "participant", "vote", "weight", "revealed", "consensus", "recordedAt"}}
		for _, round := range view.History {
			consensus := ""
			if round.Stats != nil {
				consensus = strconv.FormatFloat(round.Stats.Confidence, 'f', 2, 64)
			}
			var votes []domain.RoundVote = round.Votes
			if len(votes) == 0 {
				records = append(records, []string{
					csvSafe(round.Topic), csvSafe(round.DeckName), "", "", "", strconv.FormatBool(round.Revealed),
					consensus, round.At.UTC().Format(time.RFC3339),
				})
				continue
			}
			for _, vote := range votes {
				records = append(records, []string{
					csvSafe(round.Topic),
					csvSafe(round.DeckName),
					csvSafe(vote.Name),
					vote.Vote,
					strconv.FormatFloat(vote.Weight, 'f', -1, 64),
					strconv.FormatBool(round.Revealed),
					consensus,
					round.At.UTC().Format(time.RFC3339),
				})
			}
		}
		if err := cw.WriteAll(records); err != nil {
			writeErr(w, http.StatusInternalServerError, "could not build the export")
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"planning-poker-%s-history.csv\"", id))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	default:
		writeErr(w, http.StatusBadRequest, "unsupported export format")
	}
}

func csvSafe(value string) string {
	if value == "" {
		return value
	}
	first := value[0]
	if first == '=' || first == '+' || first == '-' || first == '@' || first == '\t' || first == '\r' {
		return "'" + value
	}
	return value
}
