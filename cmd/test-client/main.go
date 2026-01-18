package main

import (
	"context"
	"log"
	"time"

	pb "github.com/Optiq-CTO/aicontext/api/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50057", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewAIContextServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user := &pb.User{Platform: "facebook", UserId: "test-user-001"}

	// 1. Get initial context
	log.Println("1. Getting initial context...")
	res, err := c.GetUserContext(ctx, &pb.GetUserContextRequest{User: user})
	if err != nil {
		log.Fatalf("could not get context: %v", err)
	}
	log.Printf("Initial Summary: %s", res.Summary)

	// 2. Add an interaction
	log.Println("2. Adding interaction...")
	_, err = c.UpdateUserContext(ctx, &pb.UpdateUserContextRequest{
		User: user,
		NewInteraction: &pb.Interaction{
			PostId:          "post_123",
			Content:         "Hello AI Context!",
			Direction:       "outbound",
			AnalysisSummary: "User said hello.",
			Timestamp:       time.Now().Format(time.RFC3339),
		},
	})
	if err != nil {
		log.Fatalf("could not update context: %v", err)
	}

	// 3. Get updated context
	log.Println("3. Getting updated context...")
	res, err = c.GetUserContext(ctx, &pb.GetUserContextRequest{User: user})
	if err != nil {
		log.Fatalf("could not get context: %v", err)
	}
	log.Printf("Updated Summary: %s", res.Summary)
	log.Printf("History Count: %d", len(res.History))
}
