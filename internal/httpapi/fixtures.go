package httpapi

import (
	"net/http"
	"strings"
)

func (s *Server) handleFixtureSearch(w http.ResponseWriter, r *http.Request) {
	q := "%" + strings.ToLower(r.URL.Query().Get("q")) + "%"
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT fixture_id, module, package, display_name, fixture_scope, owner, tags
		FROM read_parquet(?)
		WHERE lower(display_name) LIKE ? OR lower(fixture_name) LIKE ? OR lower(package) LIKE ?
		ORDER BY display_name LIMIT 50
	`, s.store.Parquet("fixture_catalog.parquet"), q, q, q)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query fixture search")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"fixture_id", "module", "package", "display_name", "fixture_scope", "owner", "tags"})
}

func (s *Server) handleFixtureSummary(w http.ResponseWriter, r *http.Request) {
	fixtureID := r.PathValue("fixture_id")
	var displayName, pkg, owner string
	var total, failed int64
	var p50, p95 float64
	err := s.store.QueryRowContext(r.Context(), `
		SELECT any_value(c.display_name), any_value(c.package), any_value(c.owner), count(*),
			coalesce(sum(CASE WHEN status = 'fail' OR status = 'timeout' THEN 1 ELSE 0 END), 0),
			coalesce(quantile_cont(duration_ms, 0.5), 0),
			coalesce(quantile_cont(duration_ms, 0.95), 0)
		FROM read_parquet(?) a JOIN read_parquet(?) c USING(fixture_id)
		WHERE fixture_id = ?
	`, s.store.Parquet("fixture_attempts.parquet"), s.store.Parquet("fixture_catalog.parquet"), fixtureID).Scan(&displayName, &pkg, &owner, &total, &failed, &p50, &p95)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query fixture summary")
		return
	}
	if total == 0 {
		respondError(w, http.StatusNotFound, "fixture not found")
		return
	}
	var impacted int64
	_ = s.store.QueryRowContext(r.Context(), `SELECT count(DISTINCT test_id) FROM read_parquet(?) WHERE fixture_id = ? AND impact != 'none'`, s.store.Parquet("test_fixture_links.parquet"), fixtureID).Scan(&impacted)
	respondJSON(w, http.StatusOK, item{"fixture_id": fixtureID, "display_name": displayName, "package": pkg, "owner": owner, "total_attempts": total, "failure_rate": rate(failed, total), "p50_duration_ms": p50, "p95_duration_ms": p95, "impacted_tests": impacted})
}

func (s *Server) handleFixtureHistory(w http.ResponseWriter, r *http.Request) {
	fixtureID := r.PathValue("fixture_id")
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT a.fixture_attempt_id, a.started_at::VARCHAR, a.status, a.duration_ms, a.failure_category, a.failure_signature, r.run_url, r.job_url
		FROM read_parquet(?) a JOIN read_parquet(?) r USING(run_id)
		WHERE a.fixture_id = ? ORDER BY a.started_at DESC LIMIT 100
	`, s.store.Parquet("fixture_attempts.parquet"), s.store.Parquet("ci_runs.parquet"), fixtureID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query fixture history")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"fixture_attempt_id", "started_at", "status", "duration_ms", "failure_category", "failure_signature", "run_url", "job_url"})
}

func (s *Server) handleFixtureDependents(w http.ResponseWriter, r *http.Request) {
	fixtureID := r.PathValue("fixture_id")
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT l.test_id, c.display_name, c.package,
			count(*) AS attempts,
			sum(CASE WHEN l.impact IN ('blocked','failed') THEN 1 ELSE 0 END) AS impacted_attempts,
			max(l.allocated_duration_ms) AS max_allocated_duration_ms
		FROM read_parquet(?) l JOIN read_parquet(?) c USING(test_id)
		WHERE l.fixture_id = ?
		GROUP BY l.test_id, c.display_name, c.package
		ORDER BY impacted_attempts DESC, attempts DESC
	`, s.store.Parquet("test_fixture_links.parquet"), s.store.Parquet("test_catalog.parquet"), fixtureID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query fixture dependents")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"test_id", "display_name", "package", "attempts", "impacted_attempts", "max_allocated_duration_ms"})
}

func (s *Server) handleFixtureFailures(w http.ResponseWriter, r *http.Request) {
	fixtureID := r.PathValue("fixture_id")
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT fixture_attempt_id, started_at::VARCHAR, failure_category, failure_signature, error_message
		FROM read_parquet(?)
		WHERE fixture_id = ? AND status IN ('fail','timeout')
		ORDER BY started_at DESC LIMIT 100
	`, s.store.Parquet("fixture_attempts.parquet"), fixtureID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query fixture failures")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"fixture_attempt_id", "started_at", "failure_category", "failure_signature", "error_message"})
}
