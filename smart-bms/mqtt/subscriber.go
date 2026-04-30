package mqtt

import (
	"fmt"
	"log"

	paho "github.com/eclipse/paho.mqtt.golang"
)

// MessageHandler is a callback your app provides to handle incoming messages
// topic: e.g. "building/zone1/temperature"
// payload: raw JSON bytes from the ESP8266
type MessageHandler func(topic string, payload []byte)

// Subscriber wraps the Paho MQTT client
type Subscriber struct {
	client  paho.Client
	handler MessageHandler
}

// NewSubscriber creates and connects an MQTT client to the broker
func NewSubscriber(brokerURL string, handler MessageHandler) (*Subscriber, error) {
	opts := paho.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID("bms-backend")
	opts.SetAutoReconnect(true)

	s := &Subscriber{handler: handler}

	// OnConnect: subscribe to all building topics once connected
	opts.OnConnect = func(c paho.Client) {
		log.Println("[MQTT] Connected to broker")
		s.subscribeAll(c)
	}

	opts.OnConnectionLost = func(c paho.Client, err error) {
		log.Printf("[MQTT] Connection lost: %v — will auto-reconnect\n", err)
	}

	client := paho.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("mqtt connect: %w", token.Error())
	}

	s.client = client
	return s, nil
}

// subscribeAll registers subscriptions for every topic the ESP8266 publishes to
func (s *Subscriber) subscribeAll(c paho.Client) {
	topics := []string{
		"building/+/temperature", // wildcard: zone1, zone2, zone3
		"building/+/humidity",
		"building/security/pin",
		"building/exit/motion",
	}

	for _, topic := range topics {
		t := topic // capture for closure
		token := c.Subscribe(t, 1, func(_ paho.Client, msg paho.Message) {
			s.handler(msg.Topic(), msg.Payload())
		})
		token.Wait()
		if token.Error() != nil {
			log.Printf("[MQTT] Failed to subscribe to %s: %v\n", t, token.Error())
		} else {
			log.Printf("[MQTT] Subscribed to %s\n", t)
		}
	}
}

// Publish sends a command back to the ESP8266 (e.g. unlock door, toggle fan)
func (s *Subscriber) Publish(topic string, payload []byte) error {
	token := s.client.Publish(topic, 1, false, payload)
	token.Wait()
	return token.Error()
}

// Disconnect cleanly closes the MQTT connection
func (s *Subscriber) Disconnect() {
	s.client.Disconnect(500)
}
