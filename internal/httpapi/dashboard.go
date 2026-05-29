package httpapi

import "net/http"

func (s *Server) handleSuiteHealth(w http.ResponseWriter, r *http.Request) {
	f, err := parseFilters(r, s.defaultBranch)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid filters")
		return
	}
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT date::VARCHAR, branch,
			sum(total_attempts) total_attempts,
			sum(passed_attempts) passed_attempts,
			sum(test_failed_attempts) test_failed_attempts,
			sum(fixture_impacted_attempts) fixture_impacted_attempts,
			sum(total_test_duration_ms) total_test_duration_ms,
			sum(total_fixture_duration_ms) total_fixture_duration_ms
		FROM read_parquet(?)
		WHERE branch = ? AND date BETWEEN ?::DATE AND ?::DATE
		GROUP BY date, branch ORDER BY date
	`, s.store.Parquet("suite_daily_stats.parquet"), f.Branch, f.From, f.To)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query suite health")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"date", "branch", "total_attempts", "passed_attempts", "test_failed_attempts", "fixture_impacted_attempts", "total_test_duration_ms", "total_fixture_duration_ms"})
}

func (s *Server) handlePackageHealth(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT package,
			sum(total_attempts) total_attempts,
			sum(test_failed_attempts) test_failed_attempts,
			sum(fixture_impacted_attempts) fixture_impacted_attempts,
			max(p95_test_duration_ms) p95_test_duration_ms
		FROM read_parquet(?)
		GROUP BY package ORDER BY test_failed_attempts DESC, fixture_impacted_attempts DESC
	`, s.store.Parquet("suite_daily_stats.parquet"))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query package health")
		return
	}
	defer rows.Close()
	respondRows(w, rows, []string{"package", "total_attempts", "test_failed_attempts", "fixture_impacted_attempts", "p95_test_duration_ms"})
}

func (s *Server) handleFixtureHealth(w http.ResponseWriter, r *http.Request) {
	s.fixtureRanking(w, r, "failure_rate DESC, p95_duration_ms DESC")
}
