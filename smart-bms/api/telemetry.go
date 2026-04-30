package api

import (
	"encoding/json"
	"net/http"
)

// handleGetTelemetry returns the latest sensor reading per zone as JSON
func (s *Server) handleGetTelemetry(w http.ResponseWriter, r *http.Request) {
	readings, err := s.db.GetLatestReadings()
	if err != nil {
		http.Error(w, "failed to fetch readings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(readings)
}
