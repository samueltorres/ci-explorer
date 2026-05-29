package httpapi

import (
	"net/http"

	"github.com/samueltorres/ci-explorer/internal/data"
)

type Server struct {
	store         *data.Store
	defaultBranch string
	mux           *http.ServeMux
}

func New(store *data.Store, defaultBranch string) *Server {
	s := &Server{
		store:         store,
		defaultBranch: defaultBranch,
		mux:           http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	s.mux.HandleFunc("GET /api/tests", s.handleTestsList)
	s.mux.HandleFunc("GET /api/tests/search", s.handleTestSearch)
	s.mux.HandleFunc("GET /api/tests/{test_id}/summary", s.handleTestSummary)
	s.mux.HandleFunc("GET /api/tests/{test_id}/history", s.handleTestHistory)
	s.mux.HandleFunc("GET /api/tests/{test_id}/failures", s.handleTestFailures)
	s.mux.HandleFunc("GET /api/tests/{test_id}/fixtures", s.handleTestFixtures)
	s.mux.HandleFunc("GET /api/fixtures/search", s.handleFixtureSearch)
	s.mux.HandleFunc("GET /api/fixtures/{fixture_id}/summary", s.handleFixtureSummary)
	s.mux.HandleFunc("GET /api/fixtures/{fixture_id}/history", s.handleFixtureHistory)
	s.mux.HandleFunc("GET /api/fixtures/{fixture_id}/dependents", s.handleFixtureDependents)
	s.mux.HandleFunc("GET /api/fixtures/{fixture_id}/failures", s.handleFixtureFailures)
	s.mux.HandleFunc("GET /api/rankings/flaky-tests", s.handleFlakyTests)
	s.mux.HandleFunc("GET /api/rankings/slow-tests", s.handleSlowTests)
	s.mux.HandleFunc("GET /api/rankings/failure-prone-tests", s.handleFailureProneTests)
	s.mux.HandleFunc("GET /api/rankings/fixture-impacted-tests", s.handleFixtureImpactedTests)
	s.mux.HandleFunc("GET /api/rankings/slow-fixtures", s.handleSlowFixtures)
	s.mux.HandleFunc("GET /api/rankings/failure-prone-fixtures", s.handleFailureProneFixtures)
	s.mux.HandleFunc("GET /api/dashboard/suite-health", s.handleSuiteHealth)
	s.mux.HandleFunc("GET /api/dashboard/package-health", s.handlePackageHealth)
	s.mux.HandleFunc("GET /api/dashboard/fixture-health", s.handleFixtureHealth)
}
