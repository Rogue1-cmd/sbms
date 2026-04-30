package db

import (
	"fmt"
	"log"
	"smart-bms/models"
)

// SaveSensorReading inserts a climate reading into the database
func (db *DB) SaveSensorReading(r models.SensorReading) error {
	_, err := db.conn.Exec(
		`INSERT INTO sensor_readings (zone, temperature, humidity, recorded_at)
		 VALUES ($1, $2, $3, $4)`,
		r.Zone, r.Temperature, r.Humidity, r.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("SaveSensorReading: %w", err)
	}
	return nil
}

// SaveSecurityEvent logs a security event (pin attempt, lockdown, etc.)
func (db *DB) SaveSecurityEvent(e models.SecurityEvent) error {
	_, err := db.conn.Exec(
		`INSERT INTO security_events (event_type, zone, occurred_at)
		 VALUES ($1, $2, $3)`,
		e.EventType, e.Zone, e.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("SaveSecurityEvent: %w", err)
	}
	return nil
}

// GetLatestReadings returns the most recent reading per zone (for the dashboard)
func (db *DB) GetLatestReadings() ([]models.SensorReading, error) {
	rows, err := db.conn.Query(`
		SELECT DISTINCT ON (zone) zone, temperature, humidity, recorded_at
		FROM sensor_readings
		ORDER BY zone, recorded_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("GetLatestReadings: %w", err)
	}
	defer rows.Close()

	var readings []models.SensorReading
	for rows.Next() {
		var r models.SensorReading
		if err := rows.Scan(&r.Zone, &r.Temperature, &r.Humidity, &r.Timestamp); err != nil {
			log.Printf("[DB] Scan error: %v\n", err)
			continue
		}
		readings = append(readings, r)
	}
	return readings, nil
}
