package models

import "time"

// SensorReading holds climate data published by the ESP8266
type SensorReading struct {
	Zone        int       `json:"zone"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Timestamp   time.Time `json:"timestamp"`
}

// SecurityEvent records every PIN attempt at the Control Room
type SecurityEvent struct {
	EventType string    `json:"event_type"` // "pin_success", "pin_failure", "lockdown"
	Zone      int       `json:"zone"`
	Timestamp time.Time `json:"timestamp"`
}

// Command is sent from the web dashboard to control hardware
type Command struct {
	Zone   int    `json:"zone"`
	Target string `json:"target"` // "fan", "light", "buzzer", "door"
	Action string `json:"action"` // "on", "off", "open", "close", "silence"
}
