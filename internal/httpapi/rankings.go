package httpapi

import "net/http"

func (s *Server) handleFlakyTests(w http.ResponseWriter, r *http.Request) {
	s.testRanking(w, r, "fixture_impact_rate DESC, test_failure_rate DESC")
}

func (s *Server) handleSlowTests(w http.ResponseWriter, r *http.Request) {
	s.testRanking(w, r, "p95_test_duration_ms DESC")
}

func (s *Server) handleFailureProneTests(w http.ResponseWriter, r *http.Request) {
	s.testRanking(w, r, "test_failure_rate DESC, total_attempts DESC")
}

func (s *Server) handleFixtureImpactedTests(w http.ResponseWriter, r *http.Request) {
	s.testRanking(w, r, "fixture_impact_rate DESC, total_attempts DESC")
}

func (s *Server) testRanking(w http.ResponseWriter, r *http.Request, order string) {
	f, err := parseFilters(r, s.defaultBranch)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid filters")
		return
	}
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT a.test_id, c.display_name, c.package,
			count(*) total_attempts,
			avg(CASE WHEN a.outcome_reason = 'test_failure' THEN 1.0 ELSE 0.0 END) test_failure_rate,
			avg(CASE WHEN a.blocked_by_fixture_failure OR a.outcome_reason = 'fixture_failure' THEN 1.0 ELSE 0.0 END) fixture_impact_rate,
			quantile_cont(a.test_duration_ms, 0.95) p95_test_duration_ms,
			max(a.started_at)::VARCHAR last_seen
		FROM read_parquet(?) a JOIN read_parquet(?) c USING(test_id)
		WHERE a.branch = ? AND a.started_at BETWEEN ? AND ?
		GROUP BY a.test_id, c.display_name, c.package
		ORDER BY `+order+` LIMIT ? OFFSET ?
	`, s.store.Parquet("test_attempts.parquet"), s.store.Parquet("test_catalog.parquet"), f.Branch, f.From, f.To, f.Limit, f.Offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test ranking")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"test_id", "display_name", "package", "total_attempts", "test_failure_rate", "fixture_impact_rate", "p95_test_duration_ms", "last_seen"})
}

func (s *Server) handleSlowFixtures(w http.ResponseWriter, r *http.Request) {
	s.fixtureRanking(w, r, "p95_duration_ms DESC")
}

func (s *Server) handleFailureProneFixtures(w http.ResponseWriter, r *http.Request) {
	s.fixtureRanking(w, r, "failure_rate DESC, total_attempts DESC")
}

func (s *Server) fixtureRanking(w http.ResponseWriter, r *http.Request, order string) {
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT a.fixture_id, c.display_name, c.package,
			count(*) total_attempts,
			avg(CASE WHEN a.status IN ('fail','timeout') THEN 1.0 ELSE 0.0 END) failure_rate,
			quantile_cont(a.duration_ms, 0.95) p95_duration_ms,
			max(a.started_at)::VARCHAR last_seen
		FROM read_parquet(?) a JOIN read_parquet(?) c USING(fixture_id)
		GROUP BY a.fixture_id, c.display_name, c.package
		ORDER BY `+order+` LIMIT 100
	`, s.store.Parquet("fixture_attempts.parquet"), s.store.Parquet("fixture_catalog.parquet"))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query fixture ranking")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"fixture_id", "display_name", "package", "total_attempts", "failure_rate", "p95_duration_ms", "last_seen"})
}
