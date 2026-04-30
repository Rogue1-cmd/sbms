package kafka

import (
	"context"
	"log"

	"github.com/segmentio/kafka-go"
)

// HandlerFunc is a callback invoked for every message consumed from a topic
type HandlerFunc func(topic string, value []byte)

// Consumer wraps a kafka-go reader for a single topic
type Consumer struct {
	reader  *kafka.Reader
	handler HandlerFunc
}

// NewConsumer creates a consumer for a specific topic and consumer group
func NewConsumer(brokerAddr, topic, groupID string, handler HandlerFunc) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{brokerAddr},
		Topic:   topic,
		GroupID: groupID, // consumer groups allow multiple consumers to share a topic
		// MinBytes/MaxBytes control fetch sizes — these defaults are fine for our scale
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	})
	return &Consumer{reader: r, handler: handler}
}

// Start begins consuming messages in a blocking loop — run this in a goroutine
func (c *Consumer) Start(ctx context.Context) {
	log.Printf("[Kafka] Consumer started on topic '%s'\n", c.reader.Config().Topic)
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			// Context cancelled means we're shutting down intentionally
			if ctx.Err() != nil {
				log.Printf("[Kafka] Consumer shutting down: %v\n", ctx.Err())
				return
			}
			log.Printf("[Kafka] Read error: %v\n", err)
			continue
		}
		c.handler(msg.Topic, msg.Value)
	}
}

// Close shuts down the consumer cleanly
func (c *Consumer) Close() {
	if err := c.reader.Close(); err != nil {
		log.Printf("[Kafka] Consumer close error: %v\n", err)
	}
}
