package api

import (
	"log"
	"net/http"
	"smart-bms/db"
	"smart-bms/mqtt"
	"smart-bms/security"
)

// Server holds shared dependencies injected into all HTTP handlers
type Server struct {
	db         *db.DB
	mqtt       *mqtt.Subscriber
	security   *security.StateMachine
}

// New creates the Server and registers all routes
func New(database *db.DB, mqttSub *mqtt.Subscriber, sm *security.StateMachine) *Server {
	return &Server{
		db:       database,
		mqtt:     mqttSub,
		security: sm,
	}
}

// Start registers routes and begins listening on the given port
func (s *Server) Start(port string) error {
	mux := http.NewServeMux()

	// Telemetry — frontend reads sensor data
	mux.HandleFunc("GET /telemetry", s.handleGetTelemetry)

	// Commands — frontend controls hardware (fan, lights, buzzer, door)
	mux.HandleFunc("POST /command", s.handlePostCommand)

	// Auth — frontend submits Control Room PIN
	mux.HandleFunc("POST /auth/pin", s.handlePostPIN)

	// Admin reset — clears lockdown state (protect this in production!)
	mux.HandleFunc("POST /admin/reset", s.handleAdminReset)

	log.Printf("[API] Listening on %s\n", port)
	return http.ListenAndServe(port, mux)
}
