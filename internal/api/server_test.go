package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/vectora/vectora/internal/benchmark"
	"github.com/vectora/vectora/internal/db"
	"github.com/vectora/vectora/internal/router"
)

func seedTestDB(t *testing.T) *db.Store {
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
	if err := router.New(store).ComputeAllTaskPerformance(); err != nil {
		t.Fatalf("compute performance: %v", err)
	}

	t.Cleanup(func() {
		_ = store.Close()
	})

	return store
}

func TestHealthz(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	server.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", body["status"])
	}
}

func TestModelsAndScores(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	modelsReq := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	modelsRR := httptest.NewRecorder()
	server.Handler().ServeHTTP(modelsRR, modelsReq)

	if modelsRR.Code != http.StatusOK {
		t.Fatalf("expected 200 for models, got %d", modelsRR.Code)
	}

	var modelsResp struct {
		Models []benchmark.Model `json:"models"`
	}
	if err := json.Unmarshal(modelsRR.Body.Bytes(), &modelsResp); err != nil {
		t.Fatalf("decode models response: %v", err)
	}
	if len(modelsResp.Models) == 0 {
		t.Fatal("expected non-empty models list")
	}

	scoresReq := httptest.NewRequest(http.MethodGet, "/v1/models/claude-opus-4-6/scores", nil)
	scoresRR := httptest.NewRecorder()
	server.Handler().ServeHTTP(scoresRR, scoresReq)

	if scoresRR.Code != http.StatusOK {
		t.Fatalf("expected 200 for scores, got %d", scoresRR.Code)
	}

	var scoresResp struct {
		Model  benchmark.Model            `json:"model"`
		Scores []benchmark.BenchmarkScore `json:"scores"`
	}
	if err := json.Unmarshal(scoresRR.Body.Bytes(), &scoresResp); err != nil {
		t.Fatalf("decode scores response: %v", err)
	}
	if scoresResp.Model.ID != "claude-opus-4-6" {
		t.Fatalf("unexpected model in scores response: %s", scoresResp.Model.ID)
	}
	if len(scoresResp.Scores) == 0 {
		t.Fatal("expected benchmark scores in response")
	}
}

func TestCompare(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	req := httptest.NewRequest(http.MethodGet, "/v1/compare/algorithmic", nil)
	rr := httptest.NewRecorder()
	server.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp struct {
		TaskCategory benchmark.TaskCategory `json:"task_category"`
		Results      []struct {
			Rank int `json:"rank"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode compare response: %v", err)
	}
	if resp.TaskCategory != benchmark.TaskAlgorithmic {
		t.Fatalf("unexpected task category: %s", resp.TaskCategory)
	}
	if len(resp.Results) == 0 {
		t.Fatal("expected non-empty compare results")
	}
	if resp.Results[0].Rank != 1 {
		t.Fatalf("expected first rank=1, got %d", resp.Results[0].Rank)
	}
}

func TestRouteGetAndPost(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	getReq := httptest.NewRequest(http.MethodGet, "/v1/route?task_category=debugging&priority=balanced", nil)
	getRR := httptest.NewRecorder()
	server.Handler().ServeHTTP(getRR, getReq)
	if getRR.Code != http.StatusOK {
		t.Fatalf("expected 200 for GET route, got %d", getRR.Code)
	}

	var getResp struct {
		TaskCategory benchmark.TaskCategory `json:"task_category"`
		Priority     router.Priority        `json:"priority"`
		Recommended  struct {
			Model benchmark.Model `json:"model"`
		} `json:"recommended"`
	}
	if err := json.Unmarshal(getRR.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("decode GET route response: %v", err)
	}
	if getResp.TaskCategory != benchmark.TaskDebugging {
		t.Fatalf("expected debugging category, got %s", getResp.TaskCategory)
	}
	if getResp.Priority != router.PriorityBalanced {
		t.Fatalf("expected balanced priority, got %s", getResp.Priority)
	}
	if getResp.Recommended.Model.ID == "" {
		t.Fatal("expected recommended model in GET route response")
	}

	body := bytes.NewBufferString(`{"task_category":"api_crud","priority":"cost"}`)
	postReq := httptest.NewRequest(http.MethodPost, "/v1/route", body)
	postReq.Header.Set("Content-Type", "application/json")
	postRR := httptest.NewRecorder()
	server.Handler().ServeHTTP(postRR, postReq)
	if postRR.Code != http.StatusOK {
		t.Fatalf("expected 200 for POST route, got %d", postRR.Code)
	}

	var postResp struct {
		TaskCategory benchmark.TaskCategory `json:"task_category"`
		Priority     router.Priority        `json:"priority"`
	}
	if err := json.Unmarshal(postRR.Body.Bytes(), &postResp); err != nil {
		t.Fatalf("decode POST route response: %v", err)
	}
	if postResp.TaskCategory != benchmark.TaskAPICRUD {
		t.Fatalf("expected api_crud category, got %s", postResp.TaskCategory)
	}
	if postResp.Priority != router.PriorityCost {
		t.Fatalf("expected cost priority, got %s", postResp.Priority)
	}
}

func TestRouteRejectsInvalidTaskCategory(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	req := httptest.NewRequest(http.MethodGet, "/v1/route?task_category=unknown_task", nil)
	rr := httptest.NewRecorder()
	server.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestFeedbackStoreAndStats(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	feedbackPayload := `{
		"task_category":"debugging",
		"model_id":"gpt-5.2",
		"quality_score":88.5,
		"success":true,
		"latency_ms":4200,
		"input_tokens":1200,
		"output_tokens":400,
		"total_cost_usd":0.045
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/feedback", bytes.NewBufferString(feedbackPayload))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	server.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 for feedback insert, got %d", rr.Code)
	}

	statsReq := httptest.NewRequest(http.MethodGet, "/v1/feedback/stats?task_category=debugging", nil)
	statsRR := httptest.NewRecorder()
	server.Handler().ServeHTTP(statsRR, statsReq)

	if statsRR.Code != http.StatusOK {
		t.Fatalf("expected 200 for feedback stats, got %d", statsRR.Code)
	}

	var statsResp struct {
		TaskCategory benchmark.TaskCategory `json:"task_category"`
		Results      []struct {
			Model benchmark.Model `json:"model"`
			Stats struct {
				SampleCount int     `json:"sample_count"`
				AvgQuality  float64 `json:"avg_quality"`
				SuccessRate float64 `json:"success_rate"`
			} `json:"stats"`
		} `json:"results"`
	}
	if err := json.Unmarshal(statsRR.Body.Bytes(), &statsResp); err != nil {
		t.Fatalf("decode stats response: %v", err)
	}
	if statsResp.TaskCategory != benchmark.TaskDebugging {
		t.Fatalf("expected debugging category, got %s", statsResp.TaskCategory)
	}
	if len(statsResp.Results) == 0 {
		t.Fatal("expected non-empty feedback stats results")
	}
}

func TestFeedbackRejectsInvalidPayload(t *testing.T) {
	store := seedTestDB(t)
	server := NewServer(store)

	feedbackPayload := `{
		"task_category":"debugging",
		"model_id":"gpt-5.2",
		"quality_score":180,
		"success":true
	}`
	req := httptest.NewRequest(http.MethodPost, "/v1/feedback", bytes.NewBufferString(feedbackPayload))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	server.Handler().ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid feedback payload, got %d", rr.Code)
	}
}
