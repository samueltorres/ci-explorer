package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
)

func (s *Server) handleTestsList(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilters(r, s.defaultBranch)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid filters")
		return
	}
	q := "%" + strings.ToLower(r.URL.Query().Get("q")) + "%"
	rows, err := s.store.QueryContext(r.Context(), `
		WITH ranked AS (
			SELECT a.test_id, c.display_name, c.package, c.owner,
				count(*) total_attempts,
				avg(CASE WHEN a.outcome_reason = 'test_failure' THEN 1.0 ELSE 0.0 END) test_failure_rate,
				avg(CASE WHEN a.blocked_by_fixture_failure OR a.outcome_reason = 'fixture_failure' THEN 1.0 ELSE 0.0 END) fixture_impact_rate,
				quantile_cont(a.test_duration_ms, 0.95) p95_test_duration_ms,
				max(CASE WHEN a.status = 'fail' THEN a.started_at ELSE NULL END)::VARCHAR last_failed,
				max(a.started_at)::VARCHAR last_seen
			FROM read_parquet(?) a JOIN read_parquet(?) c USING(test_id)
			WHERE a.branch = ? AND a.started_at BETWEEN ? AND ?
				AND (? = '%%' OR lower(c.display_name) LIKE ? OR lower(c.package) LIKE ? OR lower(c.owner) LIKE ?)
				AND (? = '' OR a.module = ?)
				AND (? = '' OR a.package = ?)
				AND (? = '' OR a.status = ?)
			GROUP BY a.test_id, c.display_name, c.package, c.owner
		)
		SELECT * FROM ranked
		ORDER BY test_failure_rate DESC, fixture_impact_rate DESC, p95_test_duration_ms DESC
		LIMIT ? OFFSET ?
	`, s.store.Parquet("test_attempts.parquet"), s.store.Parquet("test_catalog.parquet"), f.Branch, f.From, f.To, q, q, q, q, f.Module, f.Module, f.Package, f.Package, f.Status, f.Status, f.Limit, f.Offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query tests")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"test_id", "display_name", "package", "owner", "total_attempts", "test_failure_rate", "fixture_impact_rate", "p95_test_duration_ms", "last_failed", "last_seen"})
}

func (s *Server) handleTestSearch(w http.ResponseWriter, r *http.Request) {
	q := "%" + strings.ToLower(r.URL.Query().Get("q")) + "%"
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT test_id, module, package, display_name, owner, tags
		FROM read_parquet(?)
		WHERE lower(display_name) LIKE ? OR lower(test_name) LIKE ? OR lower(package) LIKE ?
		ORDER BY display_name LIMIT 50
	`, s.store.Parquet("test_catalog.parquet"), q, q, q)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test search")
		return
	}
	defer rows.Close()
	results := []item{}
	for rows.Next() {
		var testID, module, pkg, name, owner, tags string
		if err := rows.Scan(&testID, &module, &pkg, &name, &owner, &tags); err != nil {
			respondError(w, http.StatusInternalServerError, "scan test search")
			return
		}
		results = append(results, item{"test_id": testID, "module": module, "package": pkg, "display_name": name, "owner": owner, "tags": tags})
	}
	respondJSON(w, http.StatusOK, item{"items": results})
}

func (s *Server) handleTestSummary(w http.ResponseWriter, r *http.Request) {
	testID := r.PathValue("test_id")
	f, err := parseFilters(r, s.defaultBranch)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid filters")
		return
	}
	var total, passed, failed, fixtureImpacted int64
	var p50, p95, p99 float64
	var displayName, pkg, owner sql.NullString
	err = s.store.QueryRowContext(r.Context(), `
		SELECT any_value(c.display_name), any_value(c.package), any_value(c.owner), count(*),
			coalesce(sum(CASE WHEN status = 'pass' THEN 1 ELSE 0 END), 0),
			coalesce(sum(CASE WHEN outcome_reason = 'test_failure' THEN 1 ELSE 0 END), 0),
			coalesce(sum(CASE WHEN blocked_by_fixture_failure OR outcome_reason = 'fixture_failure' THEN 1 ELSE 0 END), 0),
			coalesce(quantile_cont(test_duration_ms, 0.5), 0),
			coalesce(quantile_cont(test_duration_ms, 0.95), 0),
			coalesce(quantile_cont(test_duration_ms, 0.99), 0)
		FROM read_parquet(?) a JOIN read_parquet(?) c USING(test_id)
		WHERE a.test_id = ? AND branch = ? AND started_at BETWEEN ? AND ?
	`, s.store.Parquet("test_attempts.parquet"), s.store.Parquet("test_catalog.parquet"), testID, f.Branch, f.From, f.To).Scan(&displayName, &pkg, &owner, &total, &passed, &failed, &fixtureImpacted, &p50, &p95, &p99)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test summary")
		return
	}
	if total == 0 {
		respondError(w, http.StatusNotFound, "test not found")
		return
	}
	respondJSON(w, http.StatusOK, item{"test_id": testID, "display_name": displayName.String, "package": pkg.String, "owner": owner.String, "total_attempts": total, "pass_rate": rate(passed, total), "test_failure_rate": rate(failed, total), "fixture_impact_rate": rate(fixtureImpacted, total), "p50_test_duration_ms": p50, "p95_test_duration_ms": p95, "p99_test_duration_ms": p99})
}

func (s *Server) handleTestHistory(w http.ResponseWriter, r *http.Request) {
	testID := r.PathValue("test_id")
	f, err := parseFilters(r, s.defaultBranch)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid filters")
		return
	}
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT a.attempt_id, a.started_at::VARCHAR, a.status, a.outcome_reason, a.test_duration_ms, a.wall_duration_ms,
		       a.fixture_duration_ms, a.branch, a.commit_sha, r.workflow_name, r.job_name, r.run_url, r.job_url
		FROM read_parquet(?) a JOIN read_parquet(?) r USING(run_id)
		WHERE a.test_id = ? AND a.branch = ? AND a.started_at BETWEEN ? AND ?
		ORDER BY a.started_at DESC LIMIT ? OFFSET ?
	`, s.store.Parquet("test_attempts.parquet"), s.store.Parquet("ci_runs.parquet"), testID, f.Branch, f.From, f.To, f.Limit, f.Offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test history")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"attempt_id", "started_at", "status", "outcome_reason", "test_duration_ms", "wall_duration_ms", "fixture_duration_ms", "branch", "commit_sha", "workflow_name", "job_name", "run_url", "job_url"})
}

func (s *Server) handleTestFailures(w http.ResponseWriter, r *http.Request) {
	testID := r.PathValue("test_id")
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT f.failure_id, f.failed_at::VARCHAR, f.failure_category, f.failure_signature, f.error_message, r.run_url, r.job_url
		FROM read_parquet(?) f JOIN read_parquet(?) r USING(run_id)
		WHERE f.test_id = ? ORDER BY f.failed_at DESC LIMIT 100
	`, s.store.Parquet("test_failures.parquet"), s.store.Parquet("ci_runs.parquet"), testID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test failures")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"failure_id", "failed_at", "failure_category", "failure_signature", "error_message", "run_url", "job_url"})
}

func (s *Server) handleTestFixtures(w http.ResponseWriter, r *http.Request) {
	testID := r.PathValue("test_id")
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT c.fixture_id, c.display_name, l.relationship, l.impact, l.allocated_duration_ms, a.status, a.duration_ms, a.failure_signature
		FROM read_parquet(?) l
		JOIN read_parquet(?) c USING(fixture_id)
		JOIN read_parquet(?) a USING(fixture_attempt_id)
		WHERE l.test_id = ?
		ORDER BY a.started_at DESC LIMIT 100
	`, s.store.Parquet("test_fixture_links.parquet"), s.store.Parquet("fixture_catalog.parquet"), s.store.Parquet("fixture_attempts.parquet"), testID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test fixtures")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"fixture_id", "display_name", "relationship", "impact", "allocated_duration_ms", "status", "duration_ms", "failure_signature"})
}

func rate(n, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) / float64(total)
}

func respondRows(w http.ResponseWriter, rows *sql.Rows, columns []string) {
	results := []item{}
	for rows.Next() {
		values := make([]any, len(columns))
		ptrs := make([]any, len(columns))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			respondError(w, http.StatusInternalServerError, "scan rows")
			return
		}
		row := item{}
		for i, col := range columns {
			row[col] = normalize(values[i])
		}
		results = append(results, row)
	}
	respondJSON(w, http.StatusOK, item{"items": results})
}

func normalize(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}
