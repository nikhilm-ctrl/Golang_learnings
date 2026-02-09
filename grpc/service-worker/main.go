package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"grpc/kafka"
	userpb "grpc/proto"
)

const (
	defaultKafkaBroker = "localhost:9092"
	defaultKafkaTopic  = "users"
	defaultGroupID     = "user-worker-group"
)

func main() {
	kafkaBroker := getenv("KAFKA_BROKER", defaultKafkaBroker)
	kafkaTopic := getenv("KAFKA_TOPIC", defaultKafkaTopic)
	groupID := getenv("KAFKA_GROUP_ID", defaultGroupID)

	reader := kafka.NewReader(kafkaBroker, kafkaTopic, groupID)
	defer reader.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals to quit gracefully
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("Shutting down worker service...")
		cancel()
	}()

	log.Printf("Worker service consuming from Kafka %s topic %s group %s", kafkaBroker, kafkaTopic, groupID)

	err := kafka.ConsumeMessages(ctx, reader, func(value []byte) error {
		var req userpb.CreateUserRequest
		if err := json.Unmarshal(value, &req); err != nil {
			log.Printf("failed to unmarshal message: %v", err)
			return err
		}

		// Here you would normally call a database or another service.
		// For this example, we just log the received user.
		log.Printf("Processed user from Kafka: id=%s name=%s email=%s", req.Id, req.Name, req.Email)
		return nil
	})

	if err != nil && ctx.Err() == nil {
		log.Fatalf("error consuming messages: %v", err)
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
