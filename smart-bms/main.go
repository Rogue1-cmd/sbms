package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smart-bms/alert"
	"smart-bms/api"
	"smart-bms/config"
	"smart-bms/db"
	kafkapkg "smart-bms/kafka"
	"smart-bms/models"
	mqttpkg "smart-bms/mqtt"
	"smart-bms/security"
)

func main() {
	cfg := config.Load()

	// ── Database ──────────────────────────────────────────────────────────────
	database, err := db.New(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("Database init failed: %v", err)
	}
	defer database.Close()

	// ── Kafka Producer ────────────────────────────────────────────────────────
	producer := kafkapkg.NewProducer(cfg.KafkaBroker)
	defer producer.Close()

	// ── Telegram Alerter ──────────────────────────────────────────────────────
	alerter := alert.New(cfg.TelegramToken, cfg.TelegramChatID)

	// ── Security State Machine ────────────────────────────────────────────────
	// The lockdown callback fires when the 3rd wrong PIN is entered
	sm := security.New("1234", func() {
		msg := fmt.Sprintf("🚨 BMS LOCKDOWN — 3 failed PIN attempts at Control Room. Time: %s", time.Now().Format(time.RFC1123))
		if err := alerter.SendAlert(msg); err != nil {
			log.Printf("[Alert] Telegram send failed: %v\n", err)
		} else {
			log.Println("[Alert] Telegram lockdown alert sent")
		}
	})

	// ── MQTT Subscriber ───────────────────────────────────────────────────────
	// This handler runs every time the ESP8266 publishes a message
	mqttHandler := func(topic string, payload []byte) {
		log.Printf("[MQTT] Received on '%s': %s\n", topic, string(payload))

		ctx := context.Background()

		// Route the message to the correct Kafka topic based on the MQTT topic
		switch {
		case matchesTopic(topic, "temperature") || matchesTopic(topic, "humidity"):
			producer.Send(ctx, "sensor-readings", topic, payload)

		case matchesTopic(topic, "pin"):
			producer.Send(ctx, "security-events", topic, payload)
		}
	}

	mqttSub, err := mqttpkg.NewSubscriber(cfg.MQTTBroker, mqttHandler)
	if err != nil {
		log.Fatalf("MQTT init failed: %v", err)
	}
	defer mqttSub.Disconnect()

	// ── Kafka Consumers ───────────────────────────────────────────────────────
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Consumer 1: sensor-readings → save to DB + trigger fan if temp too high
	sensorConsumer := kafkapkg.NewConsumer(cfg.KafkaBroker, "sensor-readings", "bms-group", func(_ string, value []byte) {
		var reading models.SensorReading
		if err := json.Unmarshal(value, &reading); err != nil {
			log.Printf("[Consumer] Bad sensor payload: %v\n", err)
			return
		}
		reading.Timestamp = time.Now()
		database.SaveSensorReading(reading)

		// Auto-trigger fan if temperature exceeds threshold
		if reading.Temperature > 28.0 {
			log.Printf("[Rule] Zone %d too hot (%.1f°C) — triggering fan\n", reading.Zone, reading.Temperature)
			cmd, _ := json.Marshal(map[string]string{"action": "on"})
			mqttSub.Publish(fmt.Sprintf("building/zone%d/fan", reading.Zone), cmd)
		}
	})
	go sensorConsumer.Start(ctx)
	defer sensorConsumer.Close()

	// Consumer 2: security-events → save to DB
	securityConsumer := kafkapkg.NewConsumer(cfg.KafkaBroker, "security-events", "bms-group", func(_ string, value []byte) {
		var event models.SecurityEvent
		if err := json.Unmarshal(value, &event); err != nil {
			log.Printf("[Consumer] Bad security payload: %v\n", err)
			return
		}
		event.Timestamp = time.Now()
		database.SaveSecurityEvent(event)
	})
	go securityConsumer.Start(ctx)
	defer securityConsumer.Close()

	// ── HTTP API ──────────────────────────────────────────────────────────────
	server := api.New(database, mqttSub, sm)
	go func() {
		if err := server.Start(cfg.APIPort); err != nil {
			log.Fatalf("API server error: %v", err)
		}
	}()

	// ── Graceful Shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down BMS backend...")
}

// matchesTopic is a simple helper to check if a topic contains a keyword
func matchesTopic(topic, keyword string) bool {
	for i := 0; i <= len(topic)-len(keyword); i++ {
		if topic[i:i+len(keyword)] == keyword {
			return true
		}
	}
	return false
}
