package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/vectora/vectora/internal/benchmark"
	"github.com/vectora/vectora/internal/db"
	"github.com/vectora/vectora/internal/router"
)

// Server exposes Vectora routing capabilities over HTTP.
type Server struct {
	store  *db.Store
	router *router.Router
	mux    *http.ServeMux
}

// NewServer creates and configures a new API server.
func NewServer(store *db.Store) *Server {
	s := &Server{
		store:  store,
		router: router.New(store),
		mux:    http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

// Handler returns the HTTP handler with all routes mounted.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/healthz", s.handleHealthz)
	s.mux.HandleFunc("/v1/task-categories", s.handleTaskCategories)
	s.mux.HandleFunc("/v1/models", s.handleModels)
	s.mux.HandleFunc("/v1/models/", s.handleModelScores)
	s.mux.HandleFunc("/v1/compare/", s.handleCompare)
	s.mux.HandleFunc("/v1/route", s.handleRoute)
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTaskCategories(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"task_categories": benchmark.AllTaskCategories(),
	})
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if r.URL.Path != "/v1/models" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	models, err := s.store.GetAllModels()
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("get models: %v", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
}

func (s *Server) handleModelScores(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/v1/models/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] != "scores" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	modelID := parts[0]

	model, err := s.store.GetModelByID(modelID)
	if err != nil {
		writeError(w, http.StatusNotFound, "model not found")
		return
	}

	scores, err := s.store.GetBenchmarkScoresForModel(modelID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("get scores: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"model":  model,
		"scores": scores,
	})
}

type compareRow struct {
	Model      benchmark.Model `json:"model"`
	Score      float64         `json:"score"`
	Confidence float64         `json:"confidence"`
	CostScore  float64         `json:"cost_score"`
	Rank       int             `json:"rank"`
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	taskRaw := strings.TrimPrefix(r.URL.Path, "/v1/compare/")
	taskCategory, err := parseTaskCategory(strings.Trim(taskRaw, "/"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	perfs, err := s.store.GetTaskPerformance(taskCategory)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("get task performance: %v", err))
		return
	}
	if len(perfs) == 0 {
		writeError(w, http.StatusNotFound, "no performance data for task category")
		return
	}

	rows := make([]compareRow, 0, len(perfs))
	for i, perf := range perfs {
		model, err := s.store.GetModelByID(perf.ModelID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("get model %s: %v", perf.ModelID, err))
			return
		}
		rows = append(rows, compareRow{
			Model:      *model,
			Score:      perf.Score,
			Confidence: perf.Confidence,
			CostScore:  perf.CostScore,
			Rank:       i + 1,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"task_category": taskCategory,
		"results":       rows,
	})
}

type routeRequest struct {
	TaskCategory string `json:"task_category"`
	Priority     string `json:"priority"`
}

type routeCandidate struct {
	Model      benchmark.Model `json:"model"`
	Score      float64         `json:"score"`
	Confidence float64         `json:"confidence"`
	CostScore  float64         `json:"cost_score"`
}

type routeResponse struct {
	TaskCategory benchmark.TaskCategory `json:"task_category"`
	Priority     router.Priority        `json:"priority"`
	Recommended  routeCandidate         `json:"recommended"`
	Alternatives []routeCandidate       `json:"alternatives"`
	Reasoning    string                 `json:"reasoning"`
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleRouteFromQuery(w, r)
	case http.MethodPost:
		s.handleRouteFromBody(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleRouteFromQuery(w http.ResponseWriter, r *http.Request) {
	taskRaw := r.URL.Query().Get("task_category")
	if taskRaw == "" {
		taskRaw = r.URL.Query().Get("task")
	}
	priorityRaw := r.URL.Query().Get("priority")
	if priorityRaw == "" {
		priorityRaw = string(router.PriorityQuality)
	}

	taskCategory, priority, err := parseRouteInputs(taskRaw, priorityRaw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := s.route(taskCategory, priority)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleRouteFromBody(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req routeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Priority == "" {
		req.Priority = string(router.PriorityQuality)
	}

	taskCategory, priority, err := parseRouteInputs(req.TaskCategory, req.Priority)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := s.route(taskCategory, priority)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) route(taskCategory benchmark.TaskCategory, priority router.Priority) (*routeResponse, error) {
	perfs, err := s.store.GetTaskPerformance(taskCategory)
	if err != nil {
		return nil, fmt.Errorf("get task performance: %w", err)
	}
	if len(perfs) == 0 {
		return nil, errors.New("no performance data for task category")
	}

	perfByModel := make(map[string]benchmark.TaskPerformance, len(perfs))
	for _, perf := range perfs {
		perfByModel[perf.ModelID] = perf
	}

	decision, err := s.router.Route(taskCategory, priority)
	if err != nil {
		return nil, fmt.Errorf("route task: %w", err)
	}

	buildCandidate := func(modelID string) (routeCandidate, error) {
		model, err := s.store.GetModelByID(modelID)
		if err != nil {
			return routeCandidate{}, fmt.Errorf("get model %s: %w", modelID, err)
		}
		perf, ok := perfByModel[modelID]
		if !ok {
			return routeCandidate{}, fmt.Errorf("missing performance for model %s", modelID)
		}
		return routeCandidate{
			Model:      *model,
			Score:      perf.Score,
			Confidence: perf.Confidence,
			CostScore:  perf.CostScore,
		}, nil
	}

	recommended, err := buildCandidate(decision.RecommendedModel)
	if err != nil {
		return nil, err
	}

	alts := make([]routeCandidate, 0, len(decision.Alternatives))
	for _, alt := range decision.Alternatives {
		candidate, err := buildCandidate(alt.ModelID)
		if err != nil {
			return nil, err
		}
		alts = append(alts, candidate)
	}

	return &routeResponse{
		TaskCategory: taskCategory,
		Priority:     priority,
		Recommended:  recommended,
		Alternatives: alts,
		Reasoning:    decision.Reasoning,
	}, nil
}

func parseRouteInputs(taskRaw, priorityRaw string) (benchmark.TaskCategory, router.Priority, error) {
	taskCategory, err := parseTaskCategory(taskRaw)
	if err != nil {
		return "", "", err
	}
	priority, err := parsePriority(priorityRaw)
	if err != nil {
		return "", "", err
	}
	return taskCategory, priority, nil
}

func parseTaskCategory(raw string) (benchmark.TaskCategory, error) {
	if raw == "" {
		return "", errors.New("task_category is required")
	}
	candidate := benchmark.TaskCategory(raw)
	for _, category := range benchmark.AllTaskCategories() {
		if candidate == category {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("invalid task_category %q", raw)
}

func parsePriority(raw string) (router.Priority, error) {
	switch router.Priority(raw) {
	case router.PriorityQuality, router.PriorityCost, router.PriorityBalanced:
		return router.Priority(raw), nil
	default:
		return "", fmt.Errorf("invalid priority %q", raw)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	if err := enc.Encode(v); err != nil {
		http.Error(w, `{"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
