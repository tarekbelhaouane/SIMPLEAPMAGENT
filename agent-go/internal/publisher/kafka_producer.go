package publisher

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"apmsimpleagent/agent-go/internal/event"
	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string, topic string) *KafkaProducer {
	return &KafkaProducer{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  topic,
			Async:                  true,
			AllowAutoTopicCreation: true,
			Balancer:               &kafka.LeastBytes{},
			RequiredAcks:           kafka.RequireOne,
		},
	}
}

func (p *KafkaProducer) PublishAsync(evt event.Event) {
	go func() {
		payload, err := json.Marshal(evt)
		if err != nil {
			log.Printf("kafka marshal error: %v", err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		msg := kafka.Message{
			Key:   []byte(strconv.FormatInt(evt.Timestamp.UnixNano(), 10)),
			Value: payload,
		}

		if err := p.writer.WriteMessages(ctx, msg); err != nil {
			log.Printf("kafka publish error: %v", err)
		}
	}()
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}

