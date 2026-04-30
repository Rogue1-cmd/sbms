package kafka

import (
	"context"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

// Producer wraps a kafka-go writer
type Producer struct {
	writer *kafka.Writer
}

// NewProducer creates a Kafka producer connected to the given broker
func NewProducer(brokerAddr string) *Producer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokerAddr),
		Balancer: &kafka.LeastBytes{},
		// AllowAutoTopicCreation means we don't need to pre-create topics manually
		AllowAutoTopicCreation: true,
	}
	return &Producer{writer: w}
}

// Send forwards a message to the given Kafka topic
// key: used for partitioning (e.g. "zone1"), value: JSON payload
func (p *Producer) Send(ctx context.Context, topic, key string, value []byte) error {
	err := p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: value,
	})
	if err != nil {
		return fmt.Errorf("kafka produce to %s: %w", topic, err)
	}
	log.Printf("[Kafka] Sent to topic '%s': %s\n", topic, string(value))
	return nil
}

// Close shuts down the producer cleanly
func (p *Producer) Close() {
	if err := p.writer.Close(); err != nil {
		log.Printf("[Kafka] Producer close error: %v\n", err)
	}
}
