package ingest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/vectora/vectora/internal/benchmark"
)

// Snapshot is an import/export payload for model and benchmark data.
type Snapshot struct {
	GeneratedAt string                     `json:"generated_at,omitempty"`
	Sources     []string                   `json:"sources,omitempty"`
	Models      []benchmark.Model          `json:"models"`
	Scores      []benchmark.BenchmarkScore `json:"scores"`
}

// LoadSnapshot reads a snapshot JSON from a local file path or URL.
func LoadSnapshot(input string) (*Snapshot, error) {
	if input == "" {
		return nil, errors.New("input is required")
	}

	var reader io.ReadCloser
	var err error
	if isURL(input) {
		reader, err = fetchURL(input)
		if err != nil {
			return nil, err
		}
	} else {
		reader, err = os.Open(input)
		if err != nil {
			return nil, fmt.Errorf("open snapshot file: %w", err)
		}
	}
	defer reader.Close()

	var snap Snapshot
	if err := json.NewDecoder(reader).Decode(&snap); err != nil {
		return nil, fmt.Errorf("decode snapshot: %w", err)
	}

	if err := ValidateSnapshot(&snap); err != nil {
		return nil, err
	}

	return &snap, nil
}

// ValidateSnapshot checks snapshot integrity before ingesting.
func ValidateSnapshot(snap *Snapshot) error {
	if snap == nil {
		return errors.New("snapshot is nil")
	}
	if len(snap.Models) == 0 {
		return errors.New("snapshot models is empty")
	}
	if len(snap.Scores) == 0 {
		return errors.New("snapshot scores is empty")
	}

	modelIDs := make(map[string]struct{}, len(snap.Models))
	for _, model := range snap.Models {
		if model.ID == "" {
			return errors.New("model id is required")
		}
		if _, exists := modelIDs[model.ID]; exists {
			return fmt.Errorf("duplicate model id %q", model.ID)
		}
		modelIDs[model.ID] = struct{}{}
	}

	for _, score := range snap.Scores {
		if score.ModelID == "" {
			return errors.New("score model_id is required")
		}
		if _, exists := modelIDs[score.ModelID]; !exists {
			return fmt.Errorf("score references unknown model_id %q", score.ModelID)
		}
		if score.Benchmark == "" {
			return errors.New("score benchmark is required")
		}
		if score.Score < 0 || score.Score > 100 {
			return fmt.Errorf("score out of range for %q/%q", score.ModelID, score.Benchmark)
		}
	}
	return nil
}

func isURL(input string) bool {
	return strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://")
}

func fetchURL(rawURL string) (io.ReadCloser, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(rawURL) // #nosec G107 -- URL is an explicit user input for ingestion.
	if err != nil {
		return nil, fmt.Errorf("fetch snapshot URL: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch snapshot URL: unexpected status %d", resp.StatusCode)
	}
	return resp.Body, nil
}
