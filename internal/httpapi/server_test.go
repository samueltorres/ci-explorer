package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samueltorres/ci-explorer/internal/data"
)

func TestSmokeEndpoints(t *testing.T) {
	store, err := data.Open(context.Background(), "../../devdata/mock")
	if err != nil {
		t.Fatalf("open mock data: %v", err)
	}
	defer store.Close()

	server := New(store, "main")
	tests := []struct {
		path string
		want string
	}{
		{"/api/health", `"ok":true`},
		{"/api/tests?q=auth", "test-auth-login"},
		{"/api/tests/test-auth-login/summary", "internal/auth TestLogin"},
		{"/api/tests/test-auth-login/history", "attempt-"},
		{"/api/fixtures/fixture-db/summary", "postgres fixture"},
		{"/api/dashboard/suite-health", "total_attempts"},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.want) {
				t.Fatalf("body %q does not contain %q", rec.Body.String(), tc.want)
			}
		})
	}
}

func TestUnknownTestSummaryReturns404(t *testing.T) {
	store, err := data.Open(context.Background(), "../../devdata/mock")
	if err != nil {
		t.Fatalf("open mock data: %v", err)
	}
	defer store.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/tests/missing/summary", nil)
	rec := httptest.NewRecorder()
	New(store, "main").ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
