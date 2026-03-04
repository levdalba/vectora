package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSnapshotFromFile(t *testing.T) {
	jsonData := `{
  "generated_at": "2026-03-05T00:00:00Z",
  "models": [
    {
      "id": "test-model",
      "name": "Test Model",
      "provider": "openai",
      "input_cost_per_1m": 1,
      "output_cost_per_1m": 5,
      "context_window": 128000,
      "release_date": "2026-03"
    }
  ],
  "scores": [
    {
      "model_id": "test-model",
      "benchmark": "humaneval",
      "score": 80,
      "score_variant": "pass@1",
      "source": "test",
      "date_recorded": "2026-03"
    }
  ]
}`

	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(jsonData), 0o644); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}

	snap, err := LoadSnapshot(path)
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}

	if len(snap.Models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(snap.Models))
	}
	if len(snap.Scores) != 1 {
		t.Fatalf("expected 1 score, got %d", len(snap.Scores))
	}
}

func TestValidateSnapshotRejectsUnknownModelReference(t *testing.T) {
	jsonData := `{
  "models": [
    {
      "id": "test-model",
      "name": "Test Model",
      "provider": "openai",
      "input_cost_per_1m": 1,
      "output_cost_per_1m": 5,
      "context_window": 128000,
      "release_date": "2026-03"
    }
  ],
  "scores": [
    {
      "model_id": "other-model",
      "benchmark": "humaneval",
      "score": 80,
      "score_variant": "pass@1",
      "source": "test",
      "date_recorded": "2026-03"
    }
  ]
}`

	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, []byte(jsonData), 0o644); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}

	if _, err := LoadSnapshot(path); err == nil {
		t.Fatal("expected validation error, got nil")
	}
}
