package config

import "os"

// Config holds all runtime configuration for the BMS backend
type Config struct {
	// MQTT
	MQTTBroker string // e.g. "tcp://localhost:1883"

	// Kafka
	KafkaBroker string // e.g. "localhost:9092"

	// PostgreSQL
	PostgresDSN string // e.g. "postgres://bms_user:bms_pass@localhost:5432/bms_db?sslmode=disable"

	// Telegram
	TelegramToken  string // Bot token from @BotFather
	TelegramChatID string // Your personal chat ID

	// HTTP API
	APIPort string // e.g. ":8080"
}

// Load reads config from environment variables, falling back to defaults for local dev
func Load() *Config {
	return &Config{
		MQTTBroker:     getEnv("MQTT_BROKER", "tcp://localhost:1883"),
		KafkaBroker:    getEnv("KAFKA_BROKER", "localhost:9092"),
		PostgresDSN:    getEnv("POSTGRES_DSN", "postgres://bms_user:bms_pass@localhost:5432/bms_db?sslmode=disable"),
		TelegramToken:  getEnv("TELEGRAM_TOKEN", ""),
		TelegramChatID: getEnv("TELEGRAM_CHAT_ID", ""),
		APIPort:        getEnv("API_PORT", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
