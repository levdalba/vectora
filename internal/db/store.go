package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/vectora/vectora/internal/benchmark"
	_ "modernc.org/sqlite"
)

// Store manages the SQLite database for benchmark data.
type Store struct {
	db *sql.DB
}

// Open creates or opens the SQLite database at the given path.
func Open(dbPath string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS models (
		id            TEXT PRIMARY KEY,
		name          TEXT NOT NULL,
		provider      TEXT NOT NULL,
		input_cost    REAL NOT NULL,
		output_cost   REAL NOT NULL,
		context_window INTEGER NOT NULL,
		release_date  TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS benchmark_scores (
		model_id      TEXT NOT NULL,
		benchmark     TEXT NOT NULL,
		score         REAL NOT NULL,
		score_variant TEXT NOT NULL,
		source        TEXT NOT NULL,
		date_recorded TEXT NOT NULL,
		PRIMARY KEY (model_id, benchmark),
		FOREIGN KEY (model_id) REFERENCES models(id)
	);

	CREATE TABLE IF NOT EXISTS task_performance (
		model_id      TEXT NOT NULL,
		task_category TEXT NOT NULL,
		score         REAL NOT NULL,
		confidence    REAL NOT NULL,
		cost_score    REAL NOT NULL,
		PRIMARY KEY (model_id, task_category),
		FOREIGN KEY (model_id) REFERENCES models(id)
	);

	CREATE TABLE IF NOT EXISTS execution_feedback (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		task_category TEXT NOT NULL,
		model_id      TEXT NOT NULL,
		quality_score REAL NOT NULL,
		success       INTEGER NOT NULL,
		latency_ms    INTEGER NOT NULL DEFAULT 0,
		input_tokens  INTEGER NOT NULL DEFAULT 0,
		output_tokens INTEGER NOT NULL DEFAULT 0,
		total_cost_usd REAL NOT NULL DEFAULT 0,
		created_at    TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (model_id) REFERENCES models(id)
	);

	CREATE INDEX IF NOT EXISTS idx_feedback_task_model
		ON execution_feedback(task_category, model_id);
	`
	_, err := s.db.Exec(schema)
	return err
}

// UpsertModel inserts or updates a model record.
func (s *Store) UpsertModel(m benchmark.Model) error {
	_, err := s.db.Exec(`
		INSERT INTO models (id, name, provider, input_cost, output_cost, context_window, release_date)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, provider=excluded.provider,
			input_cost=excluded.input_cost, output_cost=excluded.output_cost,
			context_window=excluded.context_window, release_date=excluded.release_date
	`, m.ID, m.Name, m.Provider, m.InputCostPer1M, m.OutputCostPer1M, m.ContextWindow, m.ReleaseDate)
	return err
}

// UpsertBenchmarkScore inserts or updates a benchmark score.
func (s *Store) UpsertBenchmarkScore(bs benchmark.BenchmarkScore) error {
	_, err := s.db.Exec(`
		INSERT INTO benchmark_scores (model_id, benchmark, score, score_variant, source, date_recorded)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(model_id, benchmark) DO UPDATE SET
			score=excluded.score, score_variant=excluded.score_variant,
			source=excluded.source, date_recorded=excluded.date_recorded
	`, bs.ModelID, bs.Benchmark, bs.Score, bs.ScoreVariant, bs.Source, bs.DateRecorded)
	return err
}

// UpsertTaskPerformance inserts or updates a derived task performance score.
func (s *Store) UpsertTaskPerformance(tp benchmark.TaskPerformance) error {
	_, err := s.db.Exec(`
		INSERT INTO task_performance (model_id, task_category, score, confidence, cost_score)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(model_id, task_category) DO UPDATE SET
			score=excluded.score, confidence=excluded.confidence, cost_score=excluded.cost_score
	`, tp.ModelID, tp.TaskCategory, tp.Score, tp.Confidence, tp.CostScore)
	return err
}

// ResetBenchmarkData clears all routing-related data.
func (s *Store) ResetBenchmarkData() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	statements := []string{
		`DELETE FROM execution_feedback`,
		`DELETE FROM task_performance`,
		`DELETE FROM benchmark_scores`,
		`DELETE FROM models`,
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// InsertExecutionFeedback stores one real-world model outcome event.
func (s *Store) InsertExecutionFeedback(f benchmark.ExecutionFeedback) error {
	successValue := 0
	if f.Success {
		successValue = 1
	}

	_, err := s.db.Exec(`
		INSERT INTO execution_feedback (
			task_category, model_id, quality_score, success,
			latency_ms, input_tokens, output_tokens, total_cost_usd
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		f.TaskCategory,
		f.ModelID,
		f.QualityScore,
		successValue,
		f.LatencyMS,
		f.InputTokens,
		f.OutputTokens,
		f.TotalCostUSD,
	)
	return err
}

// GetAllModels returns all models from the database.
func (s *Store) GetAllModels() ([]benchmark.Model, error) {
	rows, err := s.db.Query(`SELECT id, name, provider, input_cost, output_cost, context_window, release_date FROM models ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var models []benchmark.Model
	for rows.Next() {
		var m benchmark.Model
		if err := rows.Scan(&m.ID, &m.Name, &m.Provider, &m.InputCostPer1M, &m.OutputCostPer1M, &m.ContextWindow, &m.ReleaseDate); err != nil {
			return nil, err
		}
		models = append(models, m)
	}
	return models, rows.Err()
}

// GetBenchmarkScoresForModel returns all benchmark scores for a model.
func (s *Store) GetBenchmarkScoresForModel(modelID string) ([]benchmark.BenchmarkScore, error) {
	rows, err := s.db.Query(`SELECT model_id, benchmark, score, score_variant, source, date_recorded FROM benchmark_scores WHERE model_id = ?`, modelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scores []benchmark.BenchmarkScore
	for rows.Next() {
		var bs benchmark.BenchmarkScore
		if err := rows.Scan(&bs.ModelID, &bs.Benchmark, &bs.Score, &bs.ScoreVariant, &bs.Source, &bs.DateRecorded); err != nil {
			return nil, err
		}
		scores = append(scores, bs)
	}
	return scores, rows.Err()
}

// GetTaskPerformance returns task performance for a specific category, ordered by score descending.
func (s *Store) GetTaskPerformance(category benchmark.TaskCategory) ([]benchmark.TaskPerformance, error) {
	rows, err := s.db.Query(`
		SELECT tp.model_id, tp.task_category, tp.score, tp.confidence, tp.cost_score
		FROM task_performance tp
		WHERE tp.task_category = ?
		ORDER BY tp.score DESC
	`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perfs []benchmark.TaskPerformance
	for rows.Next() {
		var tp benchmark.TaskPerformance
		if err := rows.Scan(&tp.ModelID, &tp.TaskCategory, &tp.Score, &tp.Confidence, &tp.CostScore); err != nil {
			return nil, err
		}
		perfs = append(perfs, tp)
	}
	return perfs, rows.Err()
}

// GetRuntimeStats returns aggregate runtime feedback stats for a task category.
func (s *Store) GetRuntimeStats(category benchmark.TaskCategory) ([]benchmark.RuntimeModelStats, error) {
	rows, err := s.db.Query(`
		SELECT
			model_id,
			task_category,
			COUNT(*) AS sample_count,
			AVG(quality_score) AS avg_quality,
			AVG(CASE WHEN success = 1 THEN 1.0 ELSE 0.0 END) AS success_rate,
			AVG(latency_ms) AS avg_latency_ms,
			AVG(total_cost_usd) AS avg_cost_usd,
			MAX(created_at) AS last_seen_at
		FROM execution_feedback
		WHERE task_category = ?
		GROUP BY model_id, task_category
		ORDER BY sample_count DESC, avg_quality DESC
	`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []benchmark.RuntimeModelStats
	for rows.Next() {
		var st benchmark.RuntimeModelStats
		if err := rows.Scan(
			&st.ModelID,
			&st.TaskCategory,
			&st.SampleCount,
			&st.AvgQuality,
			&st.SuccessRate,
			&st.AvgLatencyMS,
			&st.AvgCostUSD,
			&st.LastSeenAt,
		); err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, rows.Err()
}

// GetTopModelForTask returns the best model for a task category.
func (s *Store) GetTopModelForTask(category benchmark.TaskCategory) (*benchmark.TaskPerformance, error) {
	perfs, err := s.GetTaskPerformance(category)
	if err != nil {
		return nil, err
	}
	if len(perfs) == 0 {
		return nil, fmt.Errorf("no performance data for category %s", category)
	}
	return &perfs[0], nil
}

// GetTopModelForTaskByCostScore returns the best cost-efficient model for a task category.
func (s *Store) GetTopModelForTaskByCostScore(category benchmark.TaskCategory) (*benchmark.TaskPerformance, error) {
	row := s.db.QueryRow(`
		SELECT model_id, task_category, score, confidence, cost_score
		FROM task_performance
		WHERE task_category = ?
		ORDER BY cost_score DESC
		LIMIT 1
	`, category)

	var tp benchmark.TaskPerformance
	if err := row.Scan(&tp.ModelID, &tp.TaskCategory, &tp.Score, &tp.Confidence, &tp.CostScore); err != nil {
		return nil, err
	}
	return &tp, nil
}

// GetModelByID returns a single model by ID.
func (s *Store) GetModelByID(id string) (*benchmark.Model, error) {
	row := s.db.QueryRow(`SELECT id, name, provider, input_cost, output_cost, context_window, release_date FROM models WHERE id = ?`, id)
	var m benchmark.Model
	if err := row.Scan(&m.ID, &m.Name, &m.Provider, &m.InputCostPer1M, &m.OutputCostPer1M, &m.ContextWindow, &m.ReleaseDate); err != nil {
		return nil, err
	}
	return &m, nil
}
