package router

import (
	"path/filepath"
	"testing"

	"github.com/vectora/vectora/internal/benchmark"
	"github.com/vectora/vectora/internal/db"
)

func seedRouterTestDB(t *testing.T) *db.Store {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "vectora.db")
	store, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	for _, model := range benchmark.SeedModels() {
		if err := store.UpsertModel(model); err != nil {
			t.Fatalf("seed model: %v", err)
		}
	}
	for _, score := range benchmark.SeedBenchmarkScores() {
		if err := store.UpsertBenchmarkScore(score); err != nil {
			t.Fatalf("seed benchmark score: %v", err)
		}
	}
	if err := New(store).ComputeAllTaskPerformance(); err != nil {
		t.Fatalf("compute performance: %v", err)
	}

	t.Cleanup(func() {
		_ = store.Close()
	})

	return store
}

func TestRouteBlendsRuntimeFeedback(t *testing.T) {
	store := seedRouterTestDB(t)
	r := New(store)

	before, err := r.Route(benchmark.TaskDebugging, PriorityQuality)
	if err != nil {
		t.Fatalf("route before feedback: %v", err)
	}

	// Push strong runtime signal for qwen-3.5 on debugging tasks.
	for i := 0; i < 15; i++ {
		err := store.InsertExecutionFeedback(benchmark.ExecutionFeedback{
			TaskCategory: benchmark.TaskDebugging,
			ModelID:      "qwen-3.5",
			QualityScore: 100,
			Success:      true,
			LatencyMS:    500 + i,
			InputTokens:  500,
			OutputTokens: 120,
			TotalCostUSD: 0.02,
		})
		if err != nil {
			t.Fatalf("insert feedback: %v", err)
		}
	}

	after, err := r.Route(benchmark.TaskDebugging, PriorityQuality)
	if err != nil {
		t.Fatalf("route after feedback: %v", err)
	}

	if before.RecommendedModel == after.RecommendedModel && after.RecommendedModel != "qwen-3.5" {
		t.Fatalf("expected runtime signal to change routing toward qwen-3.5; before=%s after=%s", before.RecommendedModel, after.RecommendedModel)
	}
	if after.RecommendedModel != "qwen-3.5" {
		t.Fatalf("expected qwen-3.5 to be recommended after strong runtime feedback, got %s", after.RecommendedModel)
	}
}
