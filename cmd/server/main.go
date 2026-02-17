package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"product-catalog-service/internal/services"
	pb "product-catalog-service/proto/product/v1"
)

const (
	defaultPort     = "50051"
	defaultProject  = "test-project"
	defaultInstance = "test-instance"
	defaultDatabase = "test-database"
)

func main() {
	ctx := context.Background()

	port := getEnv("PORT", defaultPort)
	project := getEnv("SPANNER_PROJECT", defaultProject)
	instance := getEnv("SPANNER_INSTANCE", defaultInstance)
	database := getEnv("SPANNER_DATABASE", defaultDatabase)

	dbPath := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, instance, database)
	log.Printf("Connecting to Spanner: %s", dbPath)

	spannerClient, err := spanner.NewClient(ctx, dbPath)
	if err != nil {
		log.Fatalf("Failed to create Spanner client: %v", err)
	}
	defer spannerClient.Close()

	log.Println("Connected to Spanner successfully")

	container := services.NewContainer(spannerClient)
	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, container.ProductHandler)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down gracefully...")
		grpcServer.GracefulStop()
	}()

	log.Printf("Starting gRPC server on port %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
