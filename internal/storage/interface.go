package storage

import (
	"context"

	pb "github.com/Optiq-CTO/aicontext/api/proto"
)

// Storage defines the interface for persisting user context and interactions
type Storage interface {
	// GetLatestContext retrieves the most recent context for a user
	GetLatestContext(ctx context.Context, platform, userID string) (*pb.UserContext, error)

	// AppenInteraction saves a new interaction and returns the path or ID
	AppendInteraction(ctx context.Context, platform, userID string, interaction *pb.Interaction, summary string) error

	// UpdateKeyFacts updates the permanent knowledge for a user
	UpdateKeyFacts(ctx context.Context, platform, userID string, facts map[string]string) error
}
