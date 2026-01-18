package storage

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	pb "github.com/Optiq-CTO/aicontext/api/proto"
)

type LocalCSVStorage struct {
	baseDir string
}

func NewLocalCSVStorage(baseDir string) *LocalCSVStorage {
	return &LocalCSVStorage{baseDir: baseDir}
}

func (s *LocalCSVStorage) GetLatestContext(ctx context.Context, platform, userID string) (*pb.UserContext, error) {
	userDir := filepath.Join(s.baseDir, fmt.Sprintf("user_%s", userID))

	// Ensure directory exists
	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		return &pb.UserContext{
			User: &pb.User{Platform: platform, UserId: userID},
		}, nil
	}

	// Find the latest CSV file
	files, err := os.ReadDir(userDir)
	if err != nil {
		return nil, fmt.Errorf("reading user directory: %w", err)
	}

	var csvFiles []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), "_design-log.csv") {
			csvFiles = append(csvFiles, f.Name())
		}
	}

	if len(csvFiles) == 0 {
		return &pb.UserContext{
			User: &pb.User{Platform: platform, UserId: userID},
		}, nil
	}

	// Sort files by name (timestamp-prefixed) to get the latest
	sort.Strings(csvFiles)
	latestFile := csvFiles[len(csvFiles)-1]

	// Read the latest file to reconstruct context
	// For production, we'd probably want a more efficient way to get the cumulative summary
	// but for the CSV-based "design-log" pattern, we can treat the latest record as the current state
	f, err := os.Open(filepath.Join(userDir, latestFile))
	if err != nil {
		return nil, fmt.Errorf("opening latest context file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("reading csv: %w", err)
	}

	if len(records) < 2 { // Only header
		return &pb.UserContext{
			User: &pb.User{Platform: platform, UserId: userID},
		}, nil
	}

	// Columns: Timestamp, Direction, PostID, Content, AnalysisSummary, NewStateSummary
	latestRecord := records[len(records)-1]

	context := &pb.UserContext{
		User:       &pb.User{Platform: platform, UserId: userID},
		Summary:    latestRecord[5],
		LastPostId: latestRecord[2],
	}

	// Pull the last few interactions for history
	start := len(records) - 5
	if start < 1 {
		start = 1
	}
	for i := start; i < len(records); i++ {
		r := records[i]
		context.History = append(context.History, &pb.Interaction{
			Timestamp:       r[0],
			Direction:       r[1],
			PostId:          r[2],
			Content:         r[3],
			AnalysisSummary: r[4],
		})
	}

	return context, nil
}

func (s *LocalCSVStorage) AppendInteraction(ctx context.Context, platform, userID string, interaction *pb.Interaction, summary string) error {
	userDir := filepath.Join(s.baseDir, fmt.Sprintf("user_%s", userID))
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return fmt.Errorf("creating user directory: %w", err)
	}

	// Use timestamp for file naming as requested: <timestamp>_design-log.csv
	// Using a format that sorts well alphabetically
	filename := fmt.Sprintf("%s_design-log.csv", time.Now().Format("20060102_150405"))
	path := filepath.Join(userDir, filename)

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating context file: %w", err)
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	// Write header
	err = writer.Write([]string{"Timestamp", "Direction", "PostID", "Content", "AnalysisSummary", "NewStateSummary"})
	if err != nil {
		return err
	}

	// Write interaction record
	err = writer.Write([]string{
		interaction.Timestamp,
		interaction.Direction,
		interaction.PostId,
		interaction.Content,
		interaction.AnalysisSummary,
		summary,
	})

	return err
}

func (s *LocalCSVStorage) UpdateKeyFacts(ctx context.Context, platform, userID string, facts map[string]string) error {
	// For CSV storage, we might want to store facts in a separate .yaml or .json file in the same directory
	// since CSVs are better for append-only logs.
	// For now, let's keep it simple and focus on the interaction logs.
	return nil
}
