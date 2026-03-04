package router

import (
	"fmt"
	"math"
	"sort"

	"github.com/vectora/vectora/internal/benchmark"
	"github.com/vectora/vectora/internal/db"
)

// Router computes task performance from benchmark scores and makes routing decisions.
type Router struct {
	store *db.Store
}

// New creates a new Router.
func New(store *db.Store) *Router {
	return &Router{store: store}
}

// ComputeAllTaskPerformance calculates derived task performance for all models
// based on their benchmark scores and the benchmark-to-task mapping.
func (r *Router) ComputeAllTaskPerformance() error {
	models, err := r.store.GetAllModels()
	if err != nil {
		return fmt.Errorf("get models: %w", err)
	}

	for _, model := range models {
		scores, err := r.store.GetBenchmarkScoresForModel(model.ID)
		if err != nil {
			return fmt.Errorf("get scores for %s: %w", model.ID, err)
		}

		scoreMap := make(map[benchmark.BenchmarkName]float64)
		for _, s := range scores {
			scoreMap[s.Benchmark] = s.Score
		}

		for _, category := range benchmark.AllTaskCategories() {
			tp := r.computeTaskScore(model, scoreMap, category)
			if tp.Confidence > 0 {
				if err := r.store.UpsertTaskPerformance(tp); err != nil {
					return fmt.Errorf("upsert task perf for %s/%s: %w", model.ID, category, err)
				}
			}
		}
	}
	return nil
}

func (r *Router) computeTaskScore(model benchmark.Model, scores map[benchmark.BenchmarkName]float64, category benchmark.TaskCategory) benchmark.TaskPerformance {
	var totalScore float64
	var totalWeight float64
	var benchCount int

	// Weights for how strongly each benchmark predicts performance on a task category.
	benchWeights := map[benchmark.BenchmarkName]float64{
		benchmark.BenchSWEBench:      1.5, // Real-world tasks = high signal
		benchmark.BenchAiderPoly:     1.3, // Multi-language real coding
		benchmark.BenchTerminalBench: 1.2, // Complex system tasks
		benchmark.BenchLiveCode:      1.0, // Algorithmic
		benchmark.BenchHumanEval:     0.8, // Saturated but still useful
		benchmark.BenchMBPP:          0.7, // Simple tasks
		benchmark.BenchBigCodeBench:  1.1, // Practical coding
	}

	for benchName, taskCategories := range benchmark.BenchmarkTaskMapping {
		relevant := false
		for _, tc := range taskCategories {
			if tc == category {
				relevant = true
				break
			}
		}
		if !relevant {
			continue
		}

		score, exists := scores[benchName]
		if !exists {
			continue
		}

		weight := benchWeights[benchName]
		totalScore += score * weight
		totalWeight += weight
		benchCount++
	}

	if totalWeight == 0 {
		return benchmark.TaskPerformance{
			ModelID:      model.ID,
			TaskCategory: category,
		}
	}

	avgScore := totalScore / totalWeight
	confidence := math.Min(float64(benchCount)/3.0, 1.0) // max confidence at 3+ benchmarks

	// Cost score: quality per dollar (normalized)
	// Use average of input+output cost as proxy
	avgCost := (model.InputCostPer1M + model.OutputCostPer1M) / 2.0
	costScore := 0.0
	if avgCost > 0 {
		costScore = avgScore / avgCost
	}

	return benchmark.TaskPerformance{
		ModelID:      model.ID,
		TaskCategory: category,
		Score:        avgScore,
		Confidence:   confidence,
		CostScore:    costScore,
	}
}

// Route decides the best model for a given task category and optimization priority.
type Priority string

const (
	PriorityQuality  Priority = "quality"  // best score regardless of cost
	PriorityCost     Priority = "cost"     // best quality-per-dollar
	PriorityBalanced Priority = "balanced" // weighted combination
)

// Route returns a routing decision for the given task category and priority.
func (r *Router) Route(category benchmark.TaskCategory, priority Priority) (*benchmark.RoutingDecision, error) {
	perfs, err := r.store.GetTaskPerformance(category)
	if err != nil {
		return nil, fmt.Errorf("get task performance: %w", err)
	}
	if len(perfs) == 0 {
		return nil, fmt.Errorf("no models available for category %s", category)
	}

	// Score each model based on priority
	type scored struct {
		perf  benchmark.TaskPerformance
		final float64
	}

	runtimeStats, err := r.store.GetRuntimeStats(category)
	if err != nil {
		return nil, fmt.Errorf("get runtime stats: %w", err)
	}
	statsByModel := make(map[string]benchmark.RuntimeModelStats, len(runtimeStats))
	totalRuntimeSamples := 0
	for _, st := range runtimeStats {
		statsByModel[st.ModelID] = st
		totalRuntimeSamples += st.SampleCount
	}

	var ranked []scored
	for _, p := range perfs {
		adjusted := p
		if st, ok := statsByModel[p.ModelID]; ok {
			// Blend static benchmark priors with production outcomes.
			runtimeWeight := math.Min(0.6, float64(st.SampleCount)/10.0) // 10+ samples = max runtime influence
			runtimeScore := st.AvgQuality*0.75 + (st.SuccessRate * 100 * 0.25)
			adjusted.Score = p.Score*(1.0-runtimeWeight) + runtimeScore*runtimeWeight
			adjusted.Confidence = math.Min(1.0, p.Confidence+runtimeWeight*0.5)

			if st.AvgCostUSD > 0 {
				runtimeCostWeight := math.Min(0.5, float64(st.SampleCount)/20.0)
				runtimeCostScore := adjusted.Score / st.AvgCostUSD
				adjusted.CostScore = p.CostScore*(1.0-runtimeCostWeight) + runtimeCostScore*runtimeCostWeight
			}
		}

		var finalScore float64
		switch priority {
		case PriorityQuality:
			finalScore = adjusted.Score
		case PriorityCost:
			finalScore = adjusted.CostScore
		case PriorityBalanced:
			finalScore = adjusted.Score*0.6 + adjusted.CostScore*0.4
		default:
			finalScore = adjusted.Score
		}
		ranked = append(ranked, scored{perf: adjusted, final: finalScore})
	}

	sort.Slice(ranked, func(i, j int) bool {
		return ranked[i].final > ranked[j].final
	})

	best := ranked[0]
	model, _ := r.store.GetModelByID(best.perf.ModelID)

	reasoning := fmt.Sprintf("Selected %s for %s tasks (priority: %s). Score: %.1f, Confidence: %.0f%%, Cost efficiency: %.1f",
		model.Name, category, priority, best.perf.Score, best.perf.Confidence*100, best.perf.CostScore)
	if totalRuntimeSamples > 0 {
		reasoning += fmt.Sprintf(" Runtime feedback blended from %d sample(s).", totalRuntimeSamples)
	}

	var alts []benchmark.ModelRanking
	for i := 1; i < len(ranked) && i <= 4; i++ {
		alts = append(alts, benchmark.ModelRanking{
			ModelID:    ranked[i].perf.ModelID,
			Score:      ranked[i].perf.Score,
			CostScore:  ranked[i].perf.CostScore,
			Confidence: ranked[i].perf.Confidence,
		})
	}

	return &benchmark.RoutingDecision{
		RecommendedModel:      best.perf.ModelID,
		RecommendedScore:      best.perf.Score,
		RecommendedCostScore:  best.perf.CostScore,
		RecommendedConfidence: best.perf.Confidence,
		Alternatives:          alts,
		TaskCategory:          category,
		Reasoning:             reasoning,
	}, nil
}
