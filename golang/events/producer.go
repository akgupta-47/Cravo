// Package events publishes order lifecycle events to Kafka.
//
// Topic `order.events` (override with ORDER_EVENTS_TOPIC), keyed by order id so
// one order's events stay in order on a single partition. The FastAPI catalog
// service consumes `order.paid` to open delivery tracking.
//
// If KAFKA_BROKERS is unset the producer is a no-op, so the service still runs
// without the kafka profile; tracking just won't be created.
package events

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

type OrderEvent struct {
	Type       string    `json:"type"` // order.created | order.accepted | order.paid | order.cancelled
	OrderID    string    `json:"order_id"`
	UserID     string    `json:"user_id"`
	ShopID     string    `json:"shop_id,omitempty"`
	EtaMinutes int       `json:"eta_minutes,omitempty"`
	ProfileID  string    `json:"profile_id,omitempty"`
	Total      float64   `json:"total"`
	At         time.Time `json:"at"`
}

var (
	producer sarama.SyncProducer
	topic    = "order.events"
)

// Connect sets up the producer. Errors are logged, not fatal: Kafka is optional.
func Connect() {
	brokers := os.Getenv("KAFKA_BROKERS")
	if t := os.Getenv("ORDER_EVENTS_TOPIC"); t != "" {
		topic = t
	}
	if brokers == "" {
		log.Println("KAFKA_BROKERS not set, order events will not be published")
		return
	}

	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		producer, err = sarama.NewSyncProducer(strings.Split(brokers, ","), config)
		if err == nil {
			log.Printf("✅ Kafka producer connected to %s", brokers)
			return
		}
		log.Printf("Kafka not ready (attempt %d): %v", attempt, err)
		time.Sleep(3 * time.Second)
	}
	log.Printf("❌ Giving up on Kafka, order events disabled: %v", err)
}

// Publish sends an event; failures are logged so a Kafka hiccup never fails a request.
func Publish(evt OrderEvent) {
	if producer == nil {
		return
	}
	if evt.At.IsZero() {
		evt.At = time.Now().UTC()
	}
	body, err := json.Marshal(evt)
	if err != nil {
		log.Printf("could not encode event: %v", err)
		return
	}
	_, _, err = producer.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(evt.OrderID),
		Value: sarama.ByteEncoder(body),
	})
	if err != nil {
		log.Printf("could not publish %s for %s: %v", evt.Type, evt.OrderID, err)
	}
}

func Close() {
	if producer != nil {
		_ = producer.Close()
	}
}
