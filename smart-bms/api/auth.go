package api

import (
	"encoding/json"
	"net/http"
)

type pinRequest struct {
	PIN string `json:"pin"`
}

// handlePostPIN processes a Control Room PIN submission
func (s *Server) handlePostPIN(w http.ResponseWriter, r *http.Request) {
	var req pinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result := s.security.SubmitPIN(req.PIN)

	// Choose an appropriate HTTP status
	status := http.StatusOK
	if result.Lockdown {
		status = http.StatusForbidden
	} else if !result.Success {
		status = http.StatusUnauthorized
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(result)
}

// handleAdminReset clears the lockdown state — admin use only
func (s *Server) handleAdminReset(w http.ResponseWriter, r *http.Request) {
	s.security.Reset()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "reset successful"})
}
