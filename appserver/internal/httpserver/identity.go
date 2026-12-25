package httpserver

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/keller-cc/ihope/appserver/internal/auth"
)

func (s *Server) withInternal(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		want := strings.TrimSpace(s.ssoSecret)
		if want == "" {
			writeErr(w, http.StatusServiceUnavailable, "sso disabled")
			return
		}
		got := strings.TrimSpace(r.Header.Get("X-Internal-Token"))
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		h(w, r)
	}
}

func (s *Server) handleGameTicket(w http.ResponseWriter, r *http.Request, userID string) {
	ticket, err := s.auth.IssueGameTicket(r.Context(), userID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "ticket failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (s *Server) handleInternalOAuthToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ticket string `json:"ticket"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	p, err := s.auth.ConsumeGameTicket(r.Context(), body.Ticket)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidGameTicket) {
			writeErr(w, http.StatusUnauthorized, "invalid ticket")
			return
		}
		writeErr(w, http.StatusInternalServerError, "exchange failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": p})
}
