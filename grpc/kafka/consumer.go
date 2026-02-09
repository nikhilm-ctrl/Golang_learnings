package kafka

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// NewReader creates a Kafka reader for the given broker and topic.
func NewReader(broker, topic, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{broker},
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1e3,  // 1KB
		MaxBytes: 10e6, // 10MB
	})
}

// ConsumeMessages continuously reads messages from Kafka and passes their values to handler.
func ConsumeMessages(ctx context.Context, r *kafka.Reader, handler func(value []byte) error) error {
	for {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			// When context is canceled, exit gracefully
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}

		if err := handler(m.Value); err != nil {
			log.Printf("handler error: %v", err)
		}

		if err := r.CommitMessages(ctx, m); err != nil {
			return err
		}

		// small sleep to avoid busy loop in simple example
		time.Sleep(100 * time.Millisecond)
	}
}


