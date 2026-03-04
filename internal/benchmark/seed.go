package benchmark

// SeedModels returns all known models with pricing and metadata.
// Sources: Anthropic, OpenAI, Google, DeepSeek official docs + intuitionlabs.ai, onyx.app (March 2026)
func SeedModels() []Model {
	return []Model{
		// Anthropic
		{ID: "claude-opus-4-6", Name: "Claude Opus 4.6", Provider: ProviderAnthropic, InputCostPer1M: 5.0, OutputCostPer1M: 25.0, ContextWindow: 200000, ReleaseDate: "2025-12"},
		{ID: "claude-sonnet-4-6", Name: "Claude Sonnet 4.6", Provider: ProviderAnthropic, InputCostPer1M: 3.0, OutputCostPer1M: 15.0, ContextWindow: 200000, ReleaseDate: "2025-12"},
		{ID: "claude-sonnet-4-5", Name: "Claude Sonnet 4.5", Provider: ProviderAnthropic, InputCostPer1M: 3.0, OutputCostPer1M: 15.0, ContextWindow: 200000, ReleaseDate: "2025-10"},
		{ID: "claude-haiku-4-5", Name: "Claude Haiku 4.5", Provider: ProviderAnthropic, InputCostPer1M: 1.0, OutputCostPer1M: 5.0, ContextWindow: 200000, ReleaseDate: "2025-10"},
		{ID: "claude-opus-4", Name: "Claude Opus 4", Provider: ProviderAnthropic, InputCostPer1M: 15.0, OutputCostPer1M: 75.0, ContextWindow: 200000, ReleaseDate: "2025-05"},
		{ID: "claude-sonnet-4", Name: "Claude Sonnet 4", Provider: ProviderAnthropic, InputCostPer1M: 3.0, OutputCostPer1M: 15.0, ContextWindow: 200000, ReleaseDate: "2025-05"},

		// OpenAI
		{ID: "gpt-5.2", Name: "GPT-5.2", Provider: ProviderOpenAI, InputCostPer1M: 1.75, OutputCostPer1M: 14.0, ContextWindow: 128000, ReleaseDate: "2025-11"},
		{ID: "gpt-5.2-pro", Name: "GPT-5.2 Pro", Provider: ProviderOpenAI, InputCostPer1M: 21.0, OutputCostPer1M: 168.0, ContextWindow: 128000, ReleaseDate: "2025-11"},
		{ID: "gpt-5-mini", Name: "GPT-5 Mini", Provider: ProviderOpenAI, InputCostPer1M: 0.25, OutputCostPer1M: 2.0, ContextWindow: 32000, ReleaseDate: "2025-09"},
		{ID: "gpt-5.3-codex", Name: "GPT-5.3 Codex", Provider: ProviderOpenAI, InputCostPer1M: 10.0, OutputCostPer1M: 40.0, ContextWindow: 128000, ReleaseDate: "2026-01"},
		{ID: "gpt-4.1", Name: "GPT-4.1", Provider: ProviderOpenAI, InputCostPer1M: 2.0, OutputCostPer1M: 8.0, ContextWindow: 1000000, ReleaseDate: "2025-04"},
		{ID: "gpt-4o", Name: "GPT-4o", Provider: ProviderOpenAI, InputCostPer1M: 2.5, OutputCostPer1M: 10.0, ContextWindow: 128000, ReleaseDate: "2024-05"},
		{ID: "o3", Name: "o3", Provider: ProviderOpenAI, InputCostPer1M: 10.0, OutputCostPer1M: 40.0, ContextWindow: 200000, ReleaseDate: "2025-04"},
		{ID: "o4-mini", Name: "o4-mini", Provider: ProviderOpenAI, InputCostPer1M: 1.1, OutputCostPer1M: 4.4, ContextWindow: 200000, ReleaseDate: "2025-04"},

		// Google
		{ID: "gemini-3.1-pro", Name: "Gemini 3.1 Pro", Provider: ProviderGoogle, InputCostPer1M: 2.0, OutputCostPer1M: 12.0, ContextWindow: 2000000, ReleaseDate: "2026-01"},
		{ID: "gemini-2.5-pro", Name: "Gemini 2.5 Pro", Provider: ProviderGoogle, InputCostPer1M: 1.25, OutputCostPer1M: 10.0, ContextWindow: 2000000, ReleaseDate: "2025-03"},
		{ID: "gemini-2.5-flash", Name: "Gemini 2.5 Flash", Provider: ProviderGoogle, InputCostPer1M: 0.30, OutputCostPer1M: 2.50, ContextWindow: 2000000, ReleaseDate: "2025-05"},
		{ID: "gemini-3-flash", Name: "Gemini 3 Flash", Provider: ProviderGoogle, InputCostPer1M: 0.50, OutputCostPer1M: 3.0, ContextWindow: 2000000, ReleaseDate: "2025-11"},

		// DeepSeek
		{ID: "deepseek-r1", Name: "DeepSeek R1", Provider: ProviderDeepSeek, InputCostPer1M: 0.28, OutputCostPer1M: 0.42, ContextWindow: 128000, ReleaseDate: "2025-01"},
		{ID: "deepseek-v3.2", Name: "DeepSeek V3.2", Provider: ProviderDeepSeek, InputCostPer1M: 0.28, OutputCostPer1M: 0.42, ContextWindow: 128000, ReleaseDate: "2025-09"},

		// Moonshot
		{ID: "kimi-k2.5", Name: "Kimi K2.5", Provider: ProviderMoonshot, InputCostPer1M: 1.0, OutputCostPer1M: 4.0, ContextWindow: 262000, ReleaseDate: "2025-10"},

		// Alibaba
		{ID: "qwen-3.5", Name: "Qwen 3.5", Provider: ProviderAlibaba, InputCostPer1M: 0.50, OutputCostPer1M: 2.0, ContextWindow: 262000, ReleaseDate: "2025-11"},

		// xAI
		{ID: "grok-4", Name: "Grok 4", Provider: ProviderXAI, InputCostPer1M: 3.0, OutputCostPer1M: 15.0, ContextWindow: 131000, ReleaseDate: "2025-10"},
	}
}

// SeedBenchmarkScores returns all known benchmark scores from public sources.
// Sources: onyx.app/llm-leaderboard, lmcouncil.ai/benchmarks, model release blogs (March 2026)
func SeedBenchmarkScores() []BenchmarkScore {
	return []BenchmarkScore{
		// ── HumanEval (pass@1) ──
		{ModelID: "claude-opus-4-6", Benchmark: BenchHumanEval, Score: 95.0, ScoreVariant: "pass@1", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "gpt-5.2", Benchmark: BenchHumanEval, Score: 95.0, ScoreVariant: "pass@1", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "gpt-5.3-codex", Benchmark: BenchHumanEval, Score: 93.0, ScoreVariant: "pass@1", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "kimi-k2.5", Benchmark: BenchHumanEval, Score: 99.0, ScoreVariant: "pass@1", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "deepseek-r1", Benchmark: BenchHumanEval, Score: 90.2, ScoreVariant: "pass@1", Source: "onyx.app", DateRecorded: "2026-03"},

		// ── SWE-bench Verified (resolved %) ──
		{ModelID: "claude-opus-4-6", Benchmark: BenchSWEBench, Score: 80.8, ScoreVariant: "resolved%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "gpt-5.2", Benchmark: BenchSWEBench, Score: 80.0, ScoreVariant: "resolved%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "kimi-k2.5", Benchmark: BenchSWEBench, Score: 76.8, ScoreVariant: "resolved%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "qwen-3.5", Benchmark: BenchSWEBench, Score: 76.4, ScoreVariant: "resolved%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "gemini-2.5-pro", Benchmark: BenchSWEBench, Score: 73.1, ScoreVariant: "resolved%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "claude-sonnet-4-5", Benchmark: BenchSWEBench, Score: 64.8, ScoreVariant: "resolved%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "claude-opus-4", Benchmark: BenchSWEBench, Score: 62.2, ScoreVariant: "resolved%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "claude-sonnet-4", Benchmark: BenchSWEBench, Score: 60.6, ScoreVariant: "resolved%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "claude-haiku-4-5", Benchmark: BenchSWEBench, Score: 60.6, ScoreVariant: "resolved%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "gpt-5-mini", Benchmark: BenchSWEBench, Score: 59.2, ScoreVariant: "resolved%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "deepseek-r1", Benchmark: BenchSWEBench, Score: 49.2, ScoreVariant: "resolved%", Source: "onyx.app", DateRecorded: "2026-03"},

		// ── LiveCodeBench ──
		{ModelID: "kimi-k2.5", Benchmark: BenchLiveCode, Score: 85.0, ScoreVariant: "pass%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "qwen-3.5", Benchmark: BenchLiveCode, Score: 83.6, ScoreVariant: "pass%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "gpt-5.2", Benchmark: BenchLiveCode, Score: 80.0, ScoreVariant: "pass%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "claude-opus-4-6", Benchmark: BenchLiveCode, Score: 76.0, ScoreVariant: "pass%", Source: "onyx.app", DateRecorded: "2026-03"},
		{ModelID: "deepseek-r1", Benchmark: BenchLiveCode, Score: 65.9, ScoreVariant: "pass%", Source: "onyx.app", DateRecorded: "2026-03"},

		// ── Aider Polyglot ──
		{ModelID: "gpt-5.2", Benchmark: BenchAiderPoly, Score: 86.7, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "o3", Benchmark: BenchAiderPoly, Score: 79.6, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "gemini-2.5-pro", Benchmark: BenchAiderPoly, Score: 83.1, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "grok-4", Benchmark: BenchAiderPoly, Score: 79.6, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},

		// ── Terminal-Bench 2.0 ──
		{ModelID: "gpt-5.3-codex", Benchmark: BenchTerminalBench, Score: 75.1, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "claude-opus-4-6", Benchmark: BenchTerminalBench, Score: 69.9, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
		{ModelID: "gpt-5.2", Benchmark: BenchTerminalBench, Score: 64.9, ScoreVariant: "pass%", Source: "lmcouncil.ai", DateRecorded: "2026-03"},
	}
}
