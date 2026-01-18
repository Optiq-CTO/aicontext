package main

import (
	"log"
	"net"
	"os"

	pb "github.com/Optiq-CTO/aicontext/api/proto"
	"github.com/Optiq-CTO/aicontext/internal/service"
	"github.com/Optiq-CTO/aicontext/pkg/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "50057"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Initialize Storage
	baseDir := os.Getenv("CONTEXT_BASE_DIR")
	if baseDir == "" {
		baseDir = "../user-context" // Default relative to cmd/server
	}
	csvStorage := storage.NewLocalCSVStorage(baseDir)

	// Initialize Service
	s := grpc.NewServer()
	aiContextService := service.NewAIContextService(csvStorage)
	pb.RegisterAIContextServiceServer(s, aiContextService)

	// Register reflection service on gRPC server.
	reflection.Register(s)

	log.Printf("AIContext service listening on %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
