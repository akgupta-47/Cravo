package producer

import (
	JSON "encoding/json"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/gofiber/fiber/v2"
)

// Kafka producer for the auth-server.
//
//	user.events  {"type":"user.created","user_id":...,"email":...,"user_type":...}
//	comments     the original demo topic behind GET /api/v1/all
//
// One producer is created lazily and reused (the old code opened a new
// connection per message). Brokers come from KAFKA_BROKERS; when it is unset
// publishing is skipped so the service runs without Kafka.

var (
	once     sync.Once
	producer sarama.SyncProducer
)

func brokers() []string {
	b := os.Getenv("KAFKA_BROKERS")
	if b == "" {
		return nil
	}
	return strings.Split(b, ",")
}

func ConnectProducer(brokersUrl []string) (sarama.SyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	return sarama.NewSyncProducer(brokersUrl, config)
}

func get() sarama.SyncProducer {
	once.Do(func() {
		b := brokers()
		if b == nil {
			log.Println("KAFKA_BROKERS not set, auth events will not be published")
			return
		}
		p, err := ConnectProducer(b)
		if err != nil {
			log.Printf("Kafka unavailable, auth events disabled: %v", err)
			return
		}
		producer = p
	})
	return producer
}

func PushCommentToQueue(topic string, message []byte) error {
	p := get()
	if p == nil {
		return nil
	}
	partition, offset, err := p.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(message),
	})
	if err != nil {
		return err
	}
	log.Printf("Message is stored in topic(%s)/partition(%d)/offset(%d)\n", topic, partition, offset)
	return nil
}

// PublishUserCreated is fire-and-forget: a Kafka problem must never fail a signup.
func PublishUserCreated(userID, email, userType string) {
	body, _ := JSON.Marshal(map[string]interface{}{
		"type":      "user.created",
		"user_id":   userID,
		"email":     email,
		"user_type": userType,
		"at":        time.Now().UTC(),
	})
	go func() {
		if err := PushCommentToQueue("user.events", body); err != nil {
			log.Printf("could not publish user.created: %v", err)
		}
	}()
}

type Comment struct {
	Text string `form:"text" json:"text"`
}

// CreateComment is the original Kafka demo endpoint.
func CreateComment(c *fiber.Ctx) error {
	cmt := new(Comment)

	if err := c.BodyParser(cmt); err != nil {
		return c.Status(400).JSON(&fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	cmtToBytes, _ := JSON.Marshal(cmt)
	if err := PushCommentToQueue("comments", cmtToBytes); err != nil {
		return c.Status(500).JSON(&fiber.Map{
			"success": false,
			"message": "Error creating comment!!",
		})
	}

	return c.JSON(&fiber.Map{
		"success": true,
		"message": "Comment added successfully",
		"comment": cmt,
	})
}
