package service

import (
	"context"
	"log"
	"time"

	pb "github.com/Optiq-CTO/aicontext/api/proto"
	"github.com/Optiq-CTO/aicontext/internal/storage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AIContextService struct {
	pb.UnimplementedAIContextServiceServer
	storage storage.Storage
}

func NewAIContextService(s storage.Storage) *AIContextService {
	return &AIContextService{storage: s}
}

func (s *AIContextService) GetUserContext(ctx context.Context, req *pb.GetUserContextRequest) (*pb.UserContext, error) {
	if req.User == nil || req.User.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "missing user identity")
	}

	log.Printf("[AIContext] Fetching context for user: %s on %s", req.User.UserId, req.User.Platform)

	context, err := s.storage.GetLatestContext(ctx, req.User.Platform, req.User.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get context: %v", err)
	}

	return context, nil
}

func (s *AIContextService) UpdateUserContext(ctx context.Context, req *pb.UpdateUserContextRequest) (*pb.UpdateUserContextResponse, error) {
	if req.User == nil || req.User.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "missing user identity")
	}
	if req.NewInteraction == nil {
		return nil, status.Error(codes.InvalidArgument, "missing interaction data")
	}

	log.Printf("[AIContext] Updating context for user: %s", req.User.UserId)

	// In a full implementation, we would call Gemini here to generate a fresh "StateSummary"
	// based on the previous summary + the new interaction.
	// For now, we'll use a placeholder or simply pass through the analysis summary.

	summary := req.NewInteraction.AnalysisSummary
	if summary == "" {
		summary = "Updated via interaction " + req.NewInteraction.PostId
	}

	if req.NewInteraction.Timestamp == "" {
		req.NewInteraction.Timestamp = time.Now().Format(time.RFC3339)
	}

	err := s.storage.AppendInteraction(ctx, req.User.Platform, req.User.UserId, req.NewInteraction, summary)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update context: %v", err)
	}

	return &pb.UpdateUserContextResponse{
		Success: true,
		Message: "Context updated and logged to CSV",
	}, nil
}
