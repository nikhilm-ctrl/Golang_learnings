package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"grpc/kafka"
	userpb "grpc/proto"

	"google.golang.org/grpc"
)

const (
	defaultKafkaBroker = "localhost:9092"
	defaultKafkaTopic  = "users"
	defaultGRPCPort    = "50051"
)

type userServiceServer struct {
	userpb.UnimplementedUserServiceServer
	kafkaWriterBroker string
	kafkaTopic        string
}

func (s *userServiceServer) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	// Marshal the request as JSON and publish to Kafka
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	writer := kafka.NewWriter(s.kafkaWriterBroker, s.kafkaTopic)
	defer writer.Close()

	if err := kafka.PublishMessage(ctx, writer, []byte(req.Id), payload); err != nil {
		return nil, fmt.Errorf("failed to publish to kafka: %w", err)
	}

	return &userpb.CreateUserResponse{
		Status:  "OK",
		Message: "User published to Kafka",
	}, nil
}

func main() {
	// Read config from env with defaults
	kafkaBroker := getenv("KAFKA_BROKER", defaultKafkaBroker)
	kafkaTopic := getenv("KAFKA_TOPIC", defaultKafkaTopic)
	grpcPort := getenv("GRPC_PORT", defaultGRPCPort)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, &userServiceServer{
		kafkaWriterBroker: kafkaBroker,
		kafkaTopic:        kafkaTopic,
	})

	// graceful shutdown
	go func() {
		log.Printf("API service listening on gRPC port %s, publishing to Kafka %s topic %s", grpcPort, kafkaBroker, kafkaTopic)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	// wait for interrupt signal to gracefully shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down API service...")
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		log.Println("force stopping gRPC server")
		grpcServer.Stop()
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
