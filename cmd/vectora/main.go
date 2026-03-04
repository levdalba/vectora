package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/vectora/vectora/internal/api"
	"github.com/vectora/vectora/internal/benchmark"
	"github.com/vectora/vectora/internal/db"
	"github.com/vectora/vectora/internal/ingest"
	"github.com/vectora/vectora/internal/router"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	dbPath := os.Getenv("VECTORA_DB")
	if dbPath == "" {
		home, _ := os.UserHomeDir()
		dbPath = home + "/.vectora/vectora.db"
	}

	switch os.Args[1] {
	case "seed":
		cmdSeed(dbPath)
	case "ingest":
		cmdIngest(dbPath, os.Args[2:])
	case "models":
		cmdModels(dbPath)
	case "scores":
		cmdScores(dbPath)
	case "route":
		cmdRoute(dbPath, os.Args[2:])
	case "compare":
		cmdCompare(dbPath, os.Args[2:])
	case "feedback":
		cmdFeedback(dbPath, os.Args[2:])
	case "stats":
		cmdStats(dbPath, os.Args[2:])
	case "serve":
		cmdServe(dbPath, os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Vectora - AI Model Routing Engine

Usage:
  vectora seed                          Seed database with benchmark data
  vectora ingest [flags]                Ingest snapshot JSON from file or URL
  vectora models                        List all models
  vectora scores <model-id>             Show benchmark scores for a model
  vectora route [flags] <task-type>     Route to best model for task type
  vectora compare <task-type>           Compare all models for task type
  vectora feedback [flags]              Store runtime feedback event
  vectora stats <task-type>             Show runtime feedback stats for a task
  vectora serve [flags]                 Start HTTP API server

Task types:
  algorithmic, api_crud, refactor, debugging, security,
  frontend, data_processing, system, testing

Route flags:
  -priority   quality|cost|balanced (default: quality)
  -json       Output as JSON

Ingest flags:
  -input     Snapshot JSON path or URL (required)
  -replace   Replace existing model/benchmark data before ingest

Feedback flags:
  -task         Task category (required)
  -model        Model ID (required)
  -quality      Quality score 0-100 (required)
  -success      Success outcome true/false (default: false)
  -latency-ms   Latency in milliseconds
  -input-tokens Input token count
  -output-tokens Output token count
  -cost-usd     Total request cost in USD

Serve flags:
  -addr       HTTP listen address (default: :8080)`)
}

func cmdSeed(dbPath string) {
	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	// Seed models
	models := benchmark.SeedModels()
	for _, m := range models {
		if err := store.UpsertModel(m); err != nil {
			fatal("seed model %s: %v", m.ID, err)
		}
	}
	fmt.Printf("Seeded %d models\n", len(models))

	// Seed benchmark scores
	scores := benchmark.SeedBenchmarkScores()
	for _, s := range scores {
		if err := store.UpsertBenchmarkScore(s); err != nil {
			fatal("seed score %s/%s: %v", s.ModelID, s.Benchmark, err)
		}
	}
	fmt.Printf("Seeded %d benchmark scores\n", len(scores))

	// Compute derived task performance
	r := router.New(store)
	if err := r.ComputeAllTaskPerformance(); err != nil {
		fatal("compute task performance: %v", err)
	}
	fmt.Println("Computed task performance scores")
	fmt.Printf("\nDatabase: %s\n", dbPath)
}

func cmdIngest(dbPath string, args []string) {
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)
	input := fs.String("input", "", "Snapshot JSON path or URL")
	replace := fs.Bool("replace", false, "Replace existing model/benchmark data")
	fs.Parse(args)

	if *input == "" {
		fatal("ingest: -input is required")
	}

	snapshot, err := ingest.LoadSnapshot(*input)
	if err != nil {
		fatal("ingest: %v", err)
	}

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	if *replace {
		if err := store.ResetBenchmarkData(); err != nil {
			fatal("ingest reset: %v", err)
		}
	}

	for _, m := range snapshot.Models {
		if err := store.UpsertModel(m); err != nil {
			fatal("ingest model %s: %v", m.ID, err)
		}
	}
	for _, s := range snapshot.Scores {
		if err := store.UpsertBenchmarkScore(s); err != nil {
			fatal("ingest score %s/%s: %v", s.ModelID, s.Benchmark, err)
		}
	}

	r := router.New(store)
	if err := r.ComputeAllTaskPerformance(); err != nil {
		fatal("compute task performance: %v", err)
	}

	fmt.Printf("Ingested %d models and %d benchmark scores\n", len(snapshot.Models), len(snapshot.Scores))
	fmt.Printf("Database: %s\n", dbPath)
}

func cmdModels(dbPath string) {
	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	models, err := store.GetAllModels()
	if err != nil {
		fatal("get models: %v", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tPROVIDER\tINPUT $/M\tOUTPUT $/M\tCONTEXT")
	for _, m := range models {
		fmt.Fprintf(w, "%s\t%s\t%s\t$%.2f\t$%.2f\t%dk\n",
			m.ID, m.Name, m.Provider, m.InputCostPer1M, m.OutputCostPer1M, m.ContextWindow/1000)
	}
	w.Flush()
}

func cmdScores(dbPath string) {
	if len(os.Args) < 3 {
		fatal("usage: vectora scores <model-id>")
	}
	modelID := os.Args[2]

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	model, err := store.GetModelByID(modelID)
	if err != nil {
		fatal("model not found: %s", modelID)
	}

	scores, err := store.GetBenchmarkScoresForModel(modelID)
	if err != nil {
		fatal("get scores: %v", err)
	}

	fmt.Printf("Model: %s (%s)\n", model.Name, model.Provider)
	fmt.Printf("Cost: $%.2f input / $%.2f output per 1M tokens\n", model.InputCostPer1M, model.OutputCostPer1M)
	fmt.Printf("Context: %dk tokens\n\n", model.ContextWindow/1000)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "BENCHMARK\tSCORE\tVARIANT\tSOURCE")
	for _, s := range scores {
		fmt.Fprintf(w, "%s\t%.1f%%\t%s\t%s\n", s.Benchmark, s.Score, s.ScoreVariant, s.Source)
	}
	w.Flush()
}

func cmdRoute(dbPath string, args []string) {
	fs := flag.NewFlagSet("route", flag.ExitOnError)
	priority := fs.String("priority", "quality", "Optimization priority: quality|cost|balanced")
	asJSON := fs.Bool("json", false, "Output as JSON")
	fs.Parse(reorderFlagsFirst(args))

	if fs.NArg() < 1 {
		fatal("usage: vectora route <task-type> [-priority quality|cost|balanced] [-json]")
	}
	taskType := benchmark.TaskCategory(fs.Arg(0))

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	r := router.New(store)
	decision, err := r.Route(taskType, router.Priority(*priority))
	if err != nil {
		fatal("route: %v", err)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(decision)
		return
	}

	model, _ := store.GetModelByID(decision.RecommendedModel)
	fmt.Printf("Task: %s\n", decision.TaskCategory)
	fmt.Printf("Priority: %s\n\n", *priority)
	fmt.Printf(">>> Recommended: %s (%s)\n", model.Name, model.Provider)
	fmt.Printf("    Cost: $%.2f in / $%.2f out per 1M tokens\n", model.InputCostPer1M, model.OutputCostPer1M)
	fmt.Printf("    %s\n\n", decision.Reasoning)

	if len(decision.Alternatives) > 0 {
		fmt.Println("Alternatives:")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "  MODEL\tSCORE\tCOST EFFICIENCY")
		for _, alt := range decision.Alternatives {
			altModel, _ := store.GetModelByID(alt.ModelID)
			name := alt.ModelID
			if altModel != nil {
				name = altModel.Name
			}
			fmt.Fprintf(w, "  %s\t%.1f\t%.1f\n", name, alt.Score, alt.CostScore)
		}
		w.Flush()
	}
}

func cmdFeedback(dbPath string, args []string) {
	fs := flag.NewFlagSet("feedback", flag.ExitOnError)
	task := fs.String("task", "", "Task category")
	modelID := fs.String("model", "", "Model ID")
	quality := fs.Float64("quality", -1, "Quality score 0-100")
	success := fs.Bool("success", false, "Success outcome")
	latencyMS := fs.Int("latency-ms", 0, "Latency in milliseconds")
	inputTokens := fs.Int("input-tokens", 0, "Input token count")
	outputTokens := fs.Int("output-tokens", 0, "Output token count")
	costUSD := fs.Float64("cost-usd", 0, "Total request cost in USD")
	fs.Parse(args)

	taskCategory, err := validateTaskCategory(*task)
	if err != nil {
		fatal("feedback: %v", err)
	}
	if *modelID == "" {
		fatal("feedback: model is required")
	}
	if *quality < 0 || *quality > 100 {
		fatal("feedback: quality must be between 0 and 100")
	}
	if *latencyMS < 0 || *inputTokens < 0 || *outputTokens < 0 || *costUSD < 0 {
		fatal("feedback: numeric values must be >= 0")
	}

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	if _, err := store.GetModelByID(*modelID); err != nil {
		fatal("feedback: unknown model_id %q", *modelID)
	}

	if err := store.InsertExecutionFeedback(benchmark.ExecutionFeedback{
		TaskCategory: taskCategory,
		ModelID:      *modelID,
		QualityScore: *quality,
		Success:      *success,
		LatencyMS:    *latencyMS,
		InputTokens:  *inputTokens,
		OutputTokens: *outputTokens,
		TotalCostUSD: *costUSD,
	}); err != nil {
		fatal("feedback: %v", err)
	}

	fmt.Println("Stored feedback event")
}

func cmdServe(dbPath string, args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "HTTP listen address")
	fs.Parse(args)

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	// Keep derived task-performance fresh from whatever benchmark data is in DB.
	r := router.New(store)
	if err := r.ComputeAllTaskPerformance(); err != nil {
		fatal("compute task performance: %v", err)
	}

	server := api.NewServer(store)
	fmt.Printf("Vectora API listening on %s\n", *addr)
	fmt.Printf("Endpoints: /healthz, /v1/models, /v1/models/{id}/scores, /v1/compare/{task}, /v1/route, /v1/feedback, /v1/feedback/stats\n")

	if err := http.ListenAndServe(*addr, server.Handler()); err != nil {
		fatal("listen: %v", err)
	}
}

func reorderFlagsFirst(args []string) []string {
	if len(args) == 0 {
		return args
	}

	var flags []string
	var positional []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			// Support flags that take a separate value, e.g. -priority cost.
			if arg == "-priority" || arg == "--priority" {
				if i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
			}
			continue
		}
		positional = append(positional, arg)
	}

	return append(flags, positional...)
}

func cmdCompare(dbPath string, args []string) {
	if len(args) < 1 {
		fatal("usage: vectora compare <task-type>")
	}
	taskType := benchmark.TaskCategory(args[0])

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	perfs, err := store.GetTaskPerformance(taskType)
	if err != nil {
		fatal("get performance: %v", err)
	}

	fmt.Printf("Model comparison for: %s\n", taskType)
	fmt.Println(strings.Repeat("─", 80))

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "RANK\tMODEL\tPROVIDER\tSCORE\tCONFIDENCE\tCOST EFF.\t$/M (IN/OUT)")
	for i, p := range perfs {
		model, _ := store.GetModelByID(p.ModelID)
		name := p.ModelID
		provider := ""
		cost := ""
		if model != nil {
			name = model.Name
			provider = string(model.Provider)
			cost = fmt.Sprintf("$%.2f/$%.2f", model.InputCostPer1M, model.OutputCostPer1M)
		}
		fmt.Fprintf(w, "#%d\t%s\t%s\t%.1f\t%.0f%%\t%.1f\t%s\n",
			i+1, name, provider, p.Score, p.Confidence*100, p.CostScore, cost)
	}
	w.Flush()
}

func cmdStats(dbPath string, args []string) {
	if len(args) < 1 {
		fatal("usage: vectora stats <task-type>")
	}
	taskCategory, err := validateTaskCategory(args[0])
	if err != nil {
		fatal("stats: %v", err)
	}

	store, err := db.Open(dbPath)
	if err != nil {
		fatal("open db: %v", err)
	}
	defer store.Close()

	stats, err := store.GetRuntimeStats(taskCategory)
	if err != nil {
		fatal("stats: %v", err)
	}
	if len(stats) == 0 {
		fmt.Printf("No runtime stats for task %s\n", taskCategory)
		return
	}

	fmt.Printf("Runtime stats for: %s\n", taskCategory)
	fmt.Println(strings.Repeat("─", 96))
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "MODEL\tSAMPLES\tAVG QUALITY\tSUCCESS\tAVG LATENCY\tAVG COST\tLAST SEEN")
	for _, st := range stats {
		model, _ := store.GetModelByID(st.ModelID)
		name := st.ModelID
		if model != nil {
			name = model.Name
		}
		fmt.Fprintf(
			w,
			"%s\t%d\t%.1f\t%.1f%%\t%.0fms\t$%.5f\t%s\n",
			name,
			st.SampleCount,
			st.AvgQuality,
			st.SuccessRate*100,
			st.AvgLatencyMS,
			st.AvgCostUSD,
			st.LastSeenAt,
		)
	}
	w.Flush()
}

func validateTaskCategory(raw string) (benchmark.TaskCategory, error) {
	candidate := benchmark.TaskCategory(raw)
	for _, tc := range benchmark.AllTaskCategories() {
		if tc == candidate {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("invalid task type %q", raw)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
