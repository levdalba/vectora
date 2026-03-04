package benchmark

// Provider represents an AI model provider.
type Provider string

const (
	ProviderAnthropic Provider = "anthropic"
	ProviderOpenAI    Provider = "openai"
	ProviderGoogle    Provider = "google"
	ProviderDeepSeek  Provider = "deepseek"
	ProviderMoonshot  Provider = "moonshot"
	ProviderAlibaba   Provider = "alibaba"
	ProviderXAI       Provider = "xai"
)

// TaskCategory represents a type of coding task.
type TaskCategory string

const (
	TaskAlgorithmic    TaskCategory = "algorithmic"
	TaskAPICRUD        TaskCategory = "api_crud"
	TaskRefactor       TaskCategory = "refactor"
	TaskDebugging      TaskCategory = "debugging"
	TaskSecurity       TaskCategory = "security"
	TaskFrontend       TaskCategory = "frontend"
	TaskDataProcessing TaskCategory = "data_processing"
	TaskSystem         TaskCategory = "system"
	TaskTesting        TaskCategory = "testing"
)

// AllTaskCategories returns all defined task categories.
func AllTaskCategories() []TaskCategory {
	return []TaskCategory{
		TaskAlgorithmic, TaskAPICRUD, TaskRefactor, TaskDebugging,
		TaskSecurity, TaskFrontend, TaskDataProcessing, TaskSystem, TaskTesting,
	}
}

// BenchmarkName identifies a specific benchmark.
type BenchmarkName string

const (
	BenchHumanEval     BenchmarkName = "humaneval"
	BenchSWEBench      BenchmarkName = "swebench_verified"
	BenchLiveCode      BenchmarkName = "livecodebench"
	BenchAiderPoly     BenchmarkName = "aider_polyglot"
	BenchTerminalBench BenchmarkName = "terminal_bench_2"
	BenchMBPP          BenchmarkName = "mbpp"
	BenchBigCodeBench  BenchmarkName = "bigcodebench"
)

// BenchmarkTaskMapping maps benchmarks to the task categories they measure.
var BenchmarkTaskMapping = map[BenchmarkName][]TaskCategory{
	BenchHumanEval:     {TaskAlgorithmic, TaskAPICRUD},
	BenchSWEBench:      {TaskDebugging, TaskRefactor, TaskAPICRUD, TaskTesting},
	BenchLiveCode:      {TaskAlgorithmic},
	BenchAiderPoly:     {TaskAPICRUD, TaskRefactor, TaskFrontend},
	BenchTerminalBench: {TaskSystem, TaskDebugging},
	BenchMBPP:          {TaskAlgorithmic, TaskDataProcessing},
	BenchBigCodeBench:  {TaskAPICRUD, TaskDataProcessing, TaskSecurity},
}

// Model represents an AI model with its metadata and pricing.
type Model struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Provider        Provider `json:"provider"`
	InputCostPer1M  float64  `json:"input_cost_per_1m"`  // USD per 1M input tokens
	OutputCostPer1M float64  `json:"output_cost_per_1m"` // USD per 1M output tokens
	ContextWindow   int      `json:"context_window"`     // max tokens
	ReleaseDate     string   `json:"release_date"`       // YYYY-MM-DD approx
}

// BenchmarkScore stores a model's score on a specific benchmark.
type BenchmarkScore struct {
	ModelID      string        `json:"model_id"`
	Benchmark    BenchmarkName `json:"benchmark"`
	Score        float64       `json:"score"`         // percentage (0-100)
	ScoreVariant string        `json:"score_variant"` // e.g. "pass@1", "resolved%"
	Source       string        `json:"source"`        // where the data came from
	DateRecorded string        `json:"date_recorded"` // when this was measured
}

// TaskPerformance is a derived score for a model on a specific task category.
// Computed from benchmark scores via BenchmarkTaskMapping.
type TaskPerformance struct {
	ModelID      string       `json:"model_id"`
	TaskCategory TaskCategory `json:"task_category"`
	Score        float64      `json:"score"`      // weighted average (0-100)
	Confidence   float64      `json:"confidence"` // how many benchmarks contributed (0-1)
	CostScore    float64      `json:"cost_score"` // quality per dollar (higher = better)
}

// ExecutionFeedback captures real-world outcome data from production runs.
type ExecutionFeedback struct {
	TaskCategory TaskCategory `json:"task_category"`
	ModelID      string       `json:"model_id"`
	QualityScore float64      `json:"quality_score"` // 0-100
	Success      bool         `json:"success"`
	LatencyMS    int          `json:"latency_ms"`
	InputTokens  int          `json:"input_tokens"`
	OutputTokens int          `json:"output_tokens"`
	TotalCostUSD float64      `json:"total_cost_usd"`
}

// RuntimeModelStats aggregates execution feedback for one model and task category.
type RuntimeModelStats struct {
	ModelID      string       `json:"model_id"`
	TaskCategory TaskCategory `json:"task_category"`
	SampleCount  int          `json:"sample_count"`
	AvgQuality   float64      `json:"avg_quality"`
	SuccessRate  float64      `json:"success_rate"` // 0-1
	AvgLatencyMS float64      `json:"avg_latency_ms"`
	AvgCostUSD   float64      `json:"avg_cost_usd"`
	LastSeenAt   string       `json:"last_seen_at"`
}

// RoutingDecision is the output of the routing engine.
type RoutingDecision struct {
	RecommendedModel      string         `json:"recommended_model"`
	RecommendedScore      float64        `json:"recommended_score"`
	RecommendedCostScore  float64        `json:"recommended_cost_score"`
	RecommendedConfidence float64        `json:"recommended_confidence"`
	Alternatives          []ModelRanking `json:"alternatives"`
	TaskCategory          TaskCategory   `json:"task_category"`
	Reasoning             string         `json:"reasoning"`
}

// ModelRanking ranks a model for a specific routing decision.
type ModelRanking struct {
	ModelID    string  `json:"model_id"`
	Score      float64 `json:"score"`
	CostScore  float64 `json:"cost_score"`
	Confidence float64 `json:"confidence"`
}
