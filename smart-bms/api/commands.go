package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"smart-bms/models"
)

// handlePostCommand receives a hardware command from the dashboard and
// publishes it to the ESP8266 via MQTT
func (s *Server) handlePostCommand(w http.ResponseWriter, r *http.Request) {
	var cmd models.Command
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Build the MQTT topic the ESP8266 is subscribed to for incoming commands
	// e.g. "building/zone1/fan" or "building/zone2/light"
	topic := fmt.Sprintf("building/zone%d/%s", cmd.Zone, cmd.Target)

	payload, _ := json.Marshal(map[string]string{"action": cmd.Action})

	if err := s.mqtt.Publish(topic, payload); err != nil {
		http.Error(w, "failed to send command", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "command sent", "topic": topic})
}
