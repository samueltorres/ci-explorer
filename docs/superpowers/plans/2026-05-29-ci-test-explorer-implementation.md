# PRP CI Explorer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build PRP CI Explorer, a local Go + Next.js app that explores CI test statistics from parquet read models, with mock parquet files available for development.

**Architecture:** The Go backend owns config, schema validation, DuckDB queries, and HTTP APIs. The Next.js frontend consumes those APIs for dashboard, test ranking/detail, and fixture ranking/detail workflows. Mock parquet data is generated into `devdata/mock/` so the product can be developed without real CI data.

**Tech Stack:** Go, DuckDB via `github.com/marcboeker/go-duckdb/v2`, `net/http`, Next.js, TypeScript, CSS modules or plain CSS, parquet read models.

---

## Implementation Notes

This workspace is not currently a git repository. Do not include commit steps until the user initializes git.

Keep the implementation simple:

- No auth.
- No hosted deployment work.
- No raw log slicing.
- No generic SQL-over-HTTP endpoint.
- No transform pipeline for real `go test -json`; only mock parquet generation for local development.
- Treat `web_design/` as the visual source of truth for the frontend.
- Use the dark developer-tool style from `web_design/*/DESIGN.md`, but replace the mockup brand text with `PRP CI Explorer`.
- Do not implement the mockup chrome as product features unless the API exists. `Run Suite`, notifications, avatar, documentation, support, and settings can be presentational or omitted.
- Do not add `Test Detail` as a top-level app section. Test detail pages are reached from the Tests table.

Default backend config:

```text
CI_EXPLORER_DATA_DIR=devdata/mock
CI_EXPLORER_ADDR=:8080
CI_EXPLORER_DEFAULT_BRANCH=main
```

Default frontend config:

```text
NEXT_PUBLIC_API_BASE=http://localhost:8080
```

## File Structure

Create these files:

```text
go.mod
go.sum
cmd/ci-explorer/main.go
cmd/mockdata/main.go
internal/config/config.go
internal/data/schema.go
internal/data/store.go
internal/httpapi/server.go
internal/httpapi/filters.go
internal/httpapi/respond.go
internal/httpapi/tests.go
internal/httpapi/fixtures.go
internal/httpapi/rankings.go
internal/httpapi/dashboard.go
internal/httpapi/server_test.go
internal/testutil/parquet.go
devdata/mock/.gitkeep
web/package.json
web/next.config.ts
web/tsconfig.json
web/app/layout.tsx
web/app/page.tsx
web/app/tests/page.tsx
web/app/tests/[testId]/page.tsx
web/app/fixtures/page.tsx
web/app/fixtures/[fixtureId]/page.tsx
web/app/globals.css
web/lib/api.ts
web/lib/types.ts
web/components/MetricCard.tsx
web/components/DataTable.tsx
web/components/StatusPill.tsx
web/components/Duration.tsx
web/components/AppShell.tsx
web/components/TopBar.tsx
web/components/FilterBar.tsx
web/components/BuildTimeline.tsx
web/components/TrendBars.tsx
web/components/EmptyState.tsx
```

Responsibilities:

- `cmd/mockdata/main.go`: generate deterministic mock parquet files matching the approved schema.
- `internal/data/schema.go`: define required parquet files and required columns.
- `internal/data/store.go`: open DuckDB, validate parquet files, and expose query helpers.
- `internal/httpapi/*`: keep handlers split by product area.
- `web/lib/api.ts`: typed API client.
- `web/lib/types.ts`: shared frontend response types.
- `web/app/*`: route-level pages only; reusable UI goes in `web/components`.
- `web/components/AppShell.tsx`: PRP CI Explorer sidebar and main content frame.
- `web/components/TopBar.tsx`: page title, pipeline tabs, search input, and non-functional action chrome.
- `web/components/BuildTimeline.tsx`: compact pass/fail/fixture trend bars used on the dashboard.
- `web/components/TrendBars.tsx`: duration/status bar visualization used on test and fixture detail pages.

## Task 1: Initialize Go Backend Skeleton

**Files:**
- Create: `go.mod`
- Create: `cmd/ci-explorer/main.go`
- Create: `internal/config/config.go`

- [ ] **Step 1: Create the Go module**

Run:

```bash
go mod init github.com/samueltorres/ci-explorer
```

Expected:

```text
go: creating new go.mod: module github.com/samueltorres/ci-explorer
```

- [ ] **Step 2: Add config tests**

Create `internal/config/config_test.go`:

```go
package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("CI_EXPLORER_DATA_DIR", "")
	t.Setenv("CI_EXPLORER_ADDR", "")
	t.Setenv("CI_EXPLORER_DEFAULT_BRANCH", "")

	cfg := Load()

	if cfg.DataDir != "devdata/mock" {
		t.Fatalf("DataDir = %q, want devdata/mock", cfg.DataDir)
	}
	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q, want :8080", cfg.Addr)
	}
	if cfg.DefaultBranch != "main" {
		t.Fatalf("DefaultBranch = %q, want main", cfg.DefaultBranch)
	}
}
```

- [ ] **Step 3: Run the failing config test**

Run:

```bash
go test ./internal/config
```

Expected:

```text
FAIL
```

- [ ] **Step 4: Implement config loading**

Create `internal/config/config.go`:

```go
package config

import "os"

type Config struct {
	DataDir       string
	Addr          string
	DefaultBranch string
}

func Load() Config {
	return Config{
		DataDir:       envOrDefault("CI_EXPLORER_DATA_DIR", "devdata/mock"),
		Addr:          envOrDefault("CI_EXPLORER_ADDR", ":8080"),
		DefaultBranch: envOrDefault("CI_EXPLORER_DEFAULT_BRANCH", "main"),
	}
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
```

- [ ] **Step 5: Add a minimal main**

Create `cmd/ci-explorer/main.go`:

```go
package main

import (
	"fmt"

	"github.com/samueltorres/ci-explorer/internal/config"
)

func main() {
	cfg := config.Load()
	fmt.Printf("ci-explorer data_dir=%s addr=%s default_branch=%s\n", cfg.DataDir, cfg.Addr, cfg.DefaultBranch)
}
```

- [ ] **Step 6: Verify**

Run:

```bash
go test ./...
go run ./cmd/ci-explorer
```

Expected:

```text
ok  	github.com/samueltorres/ci-explorer/internal/config
ci-explorer data_dir=devdata/mock addr=:8080 default_branch=main
```

## Task 2: Generate Mock Parquet Data

**Files:**
- Create: `cmd/mockdata/main.go`
- Create: `devdata/mock/.gitkeep`
- Modify: `go.mod`

- [ ] **Step 1: Add DuckDB dependency**

Run:

```bash
go get github.com/marcboeker/go-duckdb/v2
```

Expected: `go.mod` and `go.sum` include `github.com/marcboeker/go-duckdb/v2`.

- [ ] **Step 2: Implement mock parquet generator**

Create `cmd/mockdata/main.go` with a deterministic generator that writes all required parquet files plus `suite_daily_stats.parquet`:

```go
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/marcboeker/go-duckdb/v2"
)

func main() {
	out := flag.String("out", "devdata/mock", "output directory for parquet files")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		panic(err)
	}

	db, err := sql.Open("duckdb", "")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := writeAll(ctx, db, *out); err != nil {
		panic(err)
	}

	fmt.Printf("wrote mock parquet files to %s\n", *out)
}

func writeAll(ctx context.Context, db *sql.DB, out string) error {
	statements := map[string]string{
		"ci_runs.parquet": `COPY (
			SELECT * FROM (VALUES
				('run-001','example/repo','main','abc001','https://github.com/example/repo/commit/abc001','ci','test-linux',101,1,'ubuntu-latest',TIMESTAMP '2026-05-01 10:00:00',TIMESTAMP '2026-05-01 10:20:00',1200000,'failure','https://github.com/example/repo/actions/runs/1','https://github.com/example/repo/actions/runs/1/job/1'),
				('run-002','example/repo','main','abc002','https://github.com/example/repo/commit/abc002','ci','test-linux',102,1,'ubuntu-latest',TIMESTAMP '2026-05-02 10:00:00',TIMESTAMP '2026-05-02 10:15:00',900000,'success','https://github.com/example/repo/actions/runs/2','https://github.com/example/repo/actions/runs/2/job/1'),
				('run-003','example/repo','feature/payments','abc003','https://github.com/example/repo/commit/abc003','ci','test-linux',103,1,'ubuntu-latest',TIMESTAMP '2026-05-03 10:00:00',TIMESTAMP '2026-05-03 10:30:00',1800000,'failure','https://github.com/example/repo/actions/runs/3','https://github.com/example/repo/actions/runs/3/job/1')
			) AS t(run_id,repo,branch,commit_sha,commit_url,workflow_name,job_name,run_number,attempt_number,runner_label,started_at,finished_at,duration_ms,status,run_url,job_url)
		) TO ? (FORMAT PARQUET)`,
		"test_catalog.parquet": `COPY (
			SELECT * FROM (VALUES
				('test-auth-login','example/repo','github.com/example/repo','internal/auth','TestLogin','', 'internal/auth TestLogin', TIMESTAMP '2026-05-01', TIMESTAMP '2026-05-03', 'platform', ['auth','critical']),
				('test-payments-retry','example/repo','github.com/example/repo','internal/payments','TestRetry','case=timeout', 'internal/payments TestRetry/case=timeout', TIMESTAMP '2026-05-01', TIMESTAMP '2026-05-03', 'payments', ['flaky']),
				('test-api-list','example/repo','github.com/example/repo','internal/api','TestList','', 'internal/api TestList', TIMESTAMP '2026-05-01', TIMESTAMP '2026-05-03', 'api', ['slow'])
			) AS t(test_id,repo,module,package,test_name,subtest_path,display_name,first_seen_at,last_seen_at,owner,tags)
		) TO ? (FORMAT PARQUET)`,
		"test_attempts.parquet": `COPY (
			SELECT * FROM (VALUES
				('attempt-001','test-auth-login','run-001','github.com/example/repo','internal/auth','TestLogin','',TIMESTAMP '2026-05-01 10:05:00',TIMESTAMP '2026-05-01 10:05:03',3000,900,2100,'fail','test_failure',false,'main','abc001'),
				('attempt-002','test-payments-retry','run-001','github.com/example/repo','internal/payments','TestRetry','case=timeout',TIMESTAMP '2026-05-01 10:06:00',TIMESTAMP '2026-05-01 10:16:00',600000,1400,598600,'fail','fixture_failure',true,'main','abc001'),
				('attempt-003','test-api-list','run-001','github.com/example/repo','internal/api','TestList','',TIMESTAMP '2026-05-01 10:07:00',TIMESTAMP '2026-05-01 10:07:09',9000,9000,0,'pass','passed',false,'main','abc001'),
				('attempt-004','test-auth-login','run-002','github.com/example/repo','internal/auth','TestLogin','',TIMESTAMP '2026-05-02 10:05:00',TIMESTAMP '2026-05-02 10:05:01',1000,800,200,'pass','passed',false,'main','abc002'),
				('attempt-005','test-payments-retry','run-002','github.com/example/repo','internal/payments','TestRetry','case=timeout',TIMESTAMP '2026-05-02 10:06:00',TIMESTAMP '2026-05-02 10:06:02',2000,1300,700,'pass','passed',false,'main','abc002'),
				('attempt-006','test-api-list','run-003','github.com/example/repo','internal/api','TestList','',TIMESTAMP '2026-05-03 10:07:00',TIMESTAMP '2026-05-03 10:07:15',15000,15000,0,'fail','test_failure',false,'feature/payments','abc003')
			) AS t(attempt_id,test_id,run_id,module,package,test_name,subtest_path,started_at,finished_at,wall_duration_ms,test_duration_ms,fixture_duration_ms,status,outcome_reason,blocked_by_fixture_failure,branch,commit_sha)
		) TO ? (FORMAT PARQUET)`,
		"test_failures.parquet": `COPY (
			SELECT * FROM (VALUES
				('failure-001','attempt-001','test-auth-login','run-001',TIMESTAMP '2026-05-01 10:05:03','assertion','login-token-mismatch','expected token to be refreshed'),
				('failure-002','attempt-006','test-api-list','run-003',TIMESTAMP '2026-05-03 10:07:15','timeout','api-list-deadline','context deadline exceeded')
			) AS t(failure_id,attempt_id,test_id,run_id,failed_at,failure_category,failure_signature,error_message)
		) TO ? (FORMAT PARQUET)`,
		"fixture_catalog.parquet": `COPY (
			SELECT * FROM (VALUES
				('fixture-db','example/repo','github.com/example/repo','internal/payments','postgres fixture','package','internal/payments postgres fixture',TIMESTAMP '2026-05-01',TIMESTAMP '2026-05-03','platform',['db','slow']),
				('fixture-auth-server','example/repo','github.com/example/repo','internal/auth','auth server fixture','package','internal/auth auth server fixture',TIMESTAMP '2026-05-01',TIMESTAMP '2026-05-03','platform',['auth'])
			) AS t(fixture_id,repo,module,package,fixture_name,fixture_scope,display_name,first_seen_at,last_seen_at,owner,tags)
		) TO ? (FORMAT PARQUET)`,
		"fixture_attempts.parquet": `COPY (
			SELECT * FROM (VALUES
				('fixture-attempt-001','fixture-db','run-001','github.com/example/repo','internal/payments',TIMESTAMP '2026-05-01 10:06:00',TIMESTAMP '2026-05-01 10:15:58',598000,'fail','timeout','postgres-start-timeout','postgres fixture did not become ready'),
				('fixture-attempt-002','fixture-auth-server','run-001','github.com/example/repo','internal/auth',TIMESTAMP '2026-05-01 10:04:58',TIMESTAMP '2026-05-01 10:05:00',2000,'pass',NULL,NULL,NULL),
				('fixture-attempt-003','fixture-db','run-002','github.com/example/repo','internal/payments',TIMESTAMP '2026-05-02 10:05:59',TIMESTAMP '2026-05-02 10:06:00',1000,'pass',NULL,NULL,NULL)
			) AS t(fixture_attempt_id,fixture_id,run_id,module,package,started_at,finished_at,duration_ms,status,failure_category,failure_signature,error_message)
		) TO ? (FORMAT PARQUET)`,
		"test_fixture_links.parquet": `COPY (
			SELECT * FROM (VALUES
				('attempt-001','test-auth-login','fixture-attempt-002','fixture-auth-server','required','none',2000),
				('attempt-002','test-payments-retry','fixture-attempt-001','fixture-db','required','failed',598600),
				('attempt-005','test-payments-retry','fixture-attempt-003','fixture-db','required','none',700)
			) AS t(attempt_id,test_id,fixture_attempt_id,fixture_id,relationship,impact,allocated_duration_ms)
		) TO ? (FORMAT PARQUET)`,
		"suite_daily_stats.parquet": `COPY (
			SELECT * FROM (VALUES
				(DATE '2026-05-01','example/repo','main','github.com/example/repo','internal/auth',1,0,1,0,0,900,900,900,900,2100),
				(DATE '2026-05-01','example/repo','main','github.com/example/repo','internal/payments',1,0,0,1,0,1400,1400,1400,1400,598600),
				(DATE '2026-05-02','example/repo','main','github.com/example/repo','internal/payments',1,1,0,0,0,1300,1300,1300,1300,700)
			) AS t(date,repo,branch,module,package,total_attempts,passed_attempts,test_failed_attempts,fixture_impacted_attempts,skipped_attempts,p50_test_duration_ms,p95_test_duration_ms,p99_test_duration_ms,total_test_duration_ms,total_fixture_duration_ms)
		) TO ? (FORMAT PARQUET)`,
	}

	for file, query := range statements {
		path := filepath.Join(out, file)
		if _, err := db.ExecContext(ctx, query, path); err != nil {
			return fmt.Errorf("write %s: %w", file, err)
		}
	}

	return nil
}
```

- [ ] **Step 3: Generate data**

Run:

```bash
go run ./cmd/mockdata -out devdata/mock
```

Expected:

```text
wrote mock parquet files to devdata/mock
```

- [ ] **Step 4: Verify files exist**

Run:

```bash
find devdata/mock -maxdepth 1 -name '*.parquet' | sort
```

Expected output includes:

```text
devdata/mock/ci_runs.parquet
devdata/mock/fixture_attempts.parquet
devdata/mock/fixture_catalog.parquet
devdata/mock/suite_daily_stats.parquet
devdata/mock/test_attempts.parquet
devdata/mock/test_catalog.parquet
devdata/mock/test_failures.parquet
devdata/mock/test_fixture_links.parquet
```

## Task 3: Add DuckDB Store and Schema Validation

**Files:**
- Create: `internal/data/schema.go`
- Create: `internal/data/store.go`
- Create: `internal/data/store_test.go`

- [ ] **Step 1: Write schema validation tests**

Create `internal/data/store_test.go`:

```go
package data

import (
	"context"
	"testing"
)

func TestOpenValidatesMockParquet(t *testing.T) {
	store, err := Open(context.Background(), "../../devdata/mock")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()
}

func TestOpenRejectsMissingDirectory(t *testing.T) {
	_, err := Open(context.Background(), "../../devdata/does-not-exist")
	if err == nil {
		t.Fatal("Open() error = nil, want error")
	}
}
```

- [ ] **Step 2: Run the failing tests**

Run:

```bash
go test ./internal/data
```

Expected: fail because `Open` is not defined.

- [ ] **Step 3: Define schema metadata**

Create `internal/data/schema.go`:

```go
package data

type parquetFile struct {
	Name     string
	Columns []string
	Optional bool
}

var parquetSchema = []parquetFile{
	{"ci_runs.parquet", []string{"run_id", "repo", "branch", "commit_sha", "commit_url", "workflow_name", "job_name", "run_number", "attempt_number", "runner_label", "started_at", "finished_at", "duration_ms", "status", "run_url", "job_url"}, false},
	{"test_catalog.parquet", []string{"test_id", "repo", "module", "package", "test_name", "subtest_path", "display_name", "first_seen_at", "last_seen_at", "owner", "tags"}, false},
	{"test_attempts.parquet", []string{"attempt_id", "test_id", "run_id", "module", "package", "test_name", "subtest_path", "started_at", "finished_at", "wall_duration_ms", "test_duration_ms", "fixture_duration_ms", "status", "outcome_reason", "blocked_by_fixture_failure", "branch", "commit_sha"}, false},
	{"test_failures.parquet", []string{"failure_id", "attempt_id", "test_id", "run_id", "failed_at", "failure_category", "failure_signature", "error_message"}, false},
	{"fixture_catalog.parquet", []string{"fixture_id", "repo", "module", "package", "fixture_name", "fixture_scope", "display_name", "first_seen_at", "last_seen_at", "owner", "tags"}, false},
	{"fixture_attempts.parquet", []string{"fixture_attempt_id", "fixture_id", "run_id", "module", "package", "started_at", "finished_at", "duration_ms", "status", "failure_category", "failure_signature", "error_message"}, false},
	{"test_fixture_links.parquet", []string{"attempt_id", "test_id", "fixture_attempt_id", "fixture_id", "relationship", "impact", "allocated_duration_ms"}, false},
	{"suite_daily_stats.parquet", []string{"date", "repo", "branch", "module", "package", "total_attempts", "passed_attempts", "test_failed_attempts", "fixture_impacted_attempts", "skipped_attempts", "p50_test_duration_ms", "p95_test_duration_ms", "p99_test_duration_ms", "total_test_duration_ms", "total_fixture_duration_ms"}, true},
}
```

- [ ] **Step 4: Implement store opening and validation**

Create `internal/data/store.go`:

```go
package data

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/marcboeker/go-duckdb/v2"
)

type Store struct {
	db      *sql.DB
	dataDir string
}

func Open(ctx context.Context, dataDir string) (*Store, error) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, err
	}
	store := &Store{db: db, dataDir: dataDir}
	if err := store.validate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, query, args...)
}

func (s *Store) path(name string) string {
	return filepath.Join(s.dataDir, name)
}

func (s *Store) validate(ctx context.Context) error {
	for _, file := range parquetSchema {
		path := s.path(file.Name)
		if _, err := os.Stat(path); err != nil {
			if file.Optional {
				continue
			}
			return fmt.Errorf("required parquet file %s: %w", file.Name, err)
		}

		rows, err := s.db.QueryContext(ctx, "DESCRIBE SELECT * FROM read_parquet(?)", path)
		if err != nil {
			return fmt.Errorf("describe %s: %w", file.Name, err)
		}
		columns := map[string]bool{}
		for rows.Next() {
			var name, typ, nullable, key, def, extra sql.NullString
			if err := rows.Scan(&name, &typ, &nullable, &key, &def, &extra); err != nil {
				rows.Close()
				return fmt.Errorf("scan schema %s: %w", file.Name, err)
			}
			columns[strings.ToLower(name.String)] = true
		}
		if err := rows.Close(); err != nil {
			return err
		}

		for _, column := range file.Columns {
			if !columns[strings.ToLower(column)] {
				return fmt.Errorf("%s missing required column %s", file.Name, column)
			}
		}
	}
	return nil
}

func (s *Store) Parquet(name string) string {
	return s.path(name)
}
```

- [ ] **Step 5: Verify**

Run:

```bash
go run ./cmd/mockdata -out devdata/mock
go test ./internal/data
```

Expected: both commands pass.

## Task 4: Add HTTP Server, Filters, and Health Endpoint

**Files:**
- Create: `internal/httpapi/server.go`
- Create: `internal/httpapi/filters.go`
- Create: `internal/httpapi/respond.go`
- Create: `internal/httpapi/server_test.go`
- Modify: `cmd/ci-explorer/main.go`

- [ ] **Step 1: Write server smoke test**

Create `internal/httpapi/server_test.go`:

```go
package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	server := New(nil, "main")
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"ok":true}`+"\n" {
		t.Fatalf("body = %q", rec.Body.String())
	}
}
```

- [ ] **Step 2: Implement response helpers**

Create `internal/httpapi/respond.go`:

```go
package httpapi

import (
	"encoding/json"
	"net/http"
)

func respondJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]any{"error": message})
}
```

- [ ] **Step 3: Implement filters**

Create `internal/httpapi/filters.go`:

```go
package httpapi

import (
	"net/http"
	"strconv"
	"time"
)

type filters struct {
	Branch  string
	From    time.Time
	To      time.Time
	Module  string
	Package string
	Status  string
	Limit   int
	Offset  int
}

func parseFilters(r *http.Request, defaultBranch string) (filters, error) {
	now := time.Now().UTC()
	q := r.URL.Query()
	f := filters{
		Branch: q.Get("branch"),
		From:   now.AddDate(0, 0, -30),
		To:     now,
		Module: q.Get("module"),
		Package: q.Get("package"),
		Status: q.Get("status"),
		Limit:  100,
	}
	if f.Branch == "" {
		f.Branch = defaultBranch
	}
	if value := q.Get("from"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return f, err
		}
		f.From = parsed
	}
	if value := q.Get("to"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return f, err
		}
		f.To = parsed.Add(24*time.Hour - time.Nanosecond)
	}
	if value := q.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 500 {
			return f, strconv.ErrSyntax
		}
		f.Limit = limit
	}
	if value := q.Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil || offset < 0 {
			return f, strconv.ErrSyntax
		}
		f.Offset = offset
	}
	return f, nil
}
```

- [ ] **Step 4: Implement server**

Create `internal/httpapi/server.go`:

```go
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
}
```

- [ ] **Step 5: Wire backend main**

Replace `cmd/ci-explorer/main.go`:

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/samueltorres/ci-explorer/internal/config"
	"github.com/samueltorres/ci-explorer/internal/data"
	"github.com/samueltorres/ci-explorer/internal/httpapi"
)

func main() {
	cfg := config.Load()
	store, err := data.Open(context.Background(), cfg.DataDir)
	if err != nil {
		log.Fatalf("open data store: %v", err)
	}
	defer store.Close()

	log.Printf("listening on %s using data dir %s", cfg.Addr, cfg.DataDir)
	if err := http.ListenAndServe(cfg.Addr, httpapi.New(store, cfg.DefaultBranch)); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 6: Verify**

Run:

```bash
go test ./...
```

Expected: all tests pass.

## Task 5: Implement Test Search and Test Detail APIs

**Files:**
- Create: `internal/httpapi/tests.go`
- Modify: `internal/httpapi/server.go`
- Modify: `internal/httpapi/server_test.go`

- [ ] **Step 1: Add API tests for test search and summary**

Append to `internal/httpapi/server_test.go`:

```go
func TestTestSearch(t *testing.T) {
	store, err := data.Open(context.Background(), "../../devdata/mock")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	server := New(store, "main")
	req := httptest.NewRequest(http.MethodGet, "/api/tests/search?q=Login", nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "test-auth-login") {
		t.Fatalf("body = %s, want test-auth-login", rec.Body.String())
	}
}

func TestTestSummaryUnknown(t *testing.T) {
	store, err := data.Open(context.Background(), "../../devdata/mock")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	server := New(store, "main")
	req := httptest.NewRequest(http.MethodGet, "/api/tests/missing/summary", nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
```

Also add these imports to `server_test.go`:

```go
import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samueltorres/ci-explorer/internal/data"
)
```

- [ ] **Step 2: Implement test handlers**

Create `internal/httpapi/tests.go`:

```go
package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
)

type testSearchResult struct {
	TestID      string   `json:"test_id"`
	Module      string   `json:"module"`
	Package     string   `json:"package"`
	DisplayName string   `json:"display_name"`
	Owner       string   `json:"owner"`
	Tags        []string `json:"tags"`
}

func (s *Server) handleTestSearch(w http.ResponseWriter, r *http.Request) {
	q := "%" + strings.ToLower(r.URL.Query().Get("q")) + "%"
	rows, err := s.store.QueryContext(r.Context(), `
		SELECT test_id, module, package, display_name, owner, tags
		FROM read_parquet(?)
		WHERE lower(display_name) LIKE ? OR lower(test_name) LIKE ? OR lower(package) LIKE ?
		ORDER BY display_name
		LIMIT 50
	`, s.store.Parquet("test_catalog.parquet"), q, q, q)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "query test search")
		return
	}
	defer rows.Close()

	results := []testSearchResult{}
	for rows.Next() {
		var item testSearchResult
		if err := rows.Scan(&item.TestID, &item.Module, &item.Package, &item.DisplayName, &item.Owner, &item.Tags); err != nil {
			respondError(w, http.StatusInternalServerError, "scan test search")
			return
		}
		results = append(results, item)
	}
	respondJSON(w, http.StatusOK, map[string]any{"items": results})
}

func (s *Server) handleTestSummary(w http.ResponseWriter, r *http.Request) {
	testID := r.PathValue("test_id")
	f, err := parseFilters(r, s.defaultBranch)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid filters")
		return
	}

	row := s.store.QueryRowContext(r.Context(), `
		SELECT
			count(*) AS total_attempts,
			sum(CASE WHEN status = 'pass' THEN 1 ELSE 0 END) AS passed_attempts,
			sum(CASE WHEN outcome_reason = 'test_failure' THEN 1 ELSE 0 END) AS test_failed_attempts,
			sum(CASE WHEN blocked_by_fixture_failure OR outcome_reason = 'fixture_failure' THEN 1 ELSE 0 END) AS fixture_impacted_attempts,
			coalesce(quantile_cont(test_duration_ms, 0.5), 0) AS p50_test_duration_ms,
			coalesce(quantile_cont(test_duration_ms, 0.95), 0) AS p95_test_duration_ms,
			coalesce(quantile_cont(test_duration_ms, 0.99), 0) AS p99_test_duration_ms
		FROM read_parquet(?)
		WHERE test_id = ? AND branch = ? AND started_at BETWEEN ? AND ?
	`, s.store.Parquet("test_attempts.parquet"), testID, f.Branch, f.From, f.To)

	var total, passed, failed, fixtureImpacted int64
	var p50, p95, p99 float64
	if err := row.Scan(&total, &passed, &failed, &fixtureImpacted, &p50, &p95, &p99); err != nil {
		respondError(w, http.StatusInternalServerError, "query test summary")
		return
	}
	if total == 0 {
		respondError(w, http.StatusNotFound, "test not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"test_id": testID,
		"total_attempts": total,
		"pass_rate": float64(passed) / float64(total),
		"test_failure_rate": float64(failed) / float64(total),
		"fixture_impact_rate": float64(fixtureImpacted) / float64(total),
		"p50_test_duration_ms": p50,
		"p95_test_duration_ms": p95,
		"p99_test_duration_ms": p99,
	})
}
```

Add this method to `internal/data/store.go`:

```go
func (s *Store) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, query, args...)
}
```

- [ ] **Step 3: Register routes**

Add to `routes()` in `internal/httpapi/server.go`:

```go
s.mux.HandleFunc("GET /api/tests/search", s.handleTestSearch)
s.mux.HandleFunc("GET /api/tests/{test_id}/summary", s.handleTestSummary)
```

- [ ] **Step 4: Remove unused imports and verify**

Run:

```bash
go test ./...
```

Expected: all tests pass.

## Task 6: Implement Remaining Backend APIs

**Files:**
- Modify: `internal/httpapi/tests.go`
- Create: `internal/httpapi/fixtures.go`
- Create: `internal/httpapi/rankings.go`
- Create: `internal/httpapi/dashboard.go`
- Modify: `internal/httpapi/server.go`
- Modify: `internal/httpapi/server_test.go`

- [ ] **Step 1: Add endpoint smoke tests**

Add table-driven tests in `server_test.go` that call these paths and assert `200`:

```go
paths := []string{
	"/api/tests/test-auth-login/history",
	"/api/tests/test-auth-login/failures",
	"/api/tests/test-payments-retry/fixtures",
	"/api/fixtures/search?q=postgres",
	"/api/fixtures/fixture-db/summary",
	"/api/fixtures/fixture-db/history",
	"/api/fixtures/fixture-db/dependents",
	"/api/fixtures/fixture-db/failures",
	"/api/rankings/flaky-tests",
	"/api/rankings/slow-tests",
	"/api/rankings/failure-prone-tests",
	"/api/rankings/fixture-impacted-tests",
	"/api/rankings/slow-fixtures",
	"/api/rankings/failure-prone-fixtures",
	"/api/dashboard/suite-health",
	"/api/dashboard/package-health",
	"/api/dashboard/fixture-health",
}
```

- [ ] **Step 2: Implement handlers with direct DuckDB queries**

Use the same pattern as Task 5:

- Parse filters with `parseFilters`.
- Query only the parquet files needed for that endpoint.
- Return compact JSON objects shaped for UI pages.
- Return `404` when a requested test or fixture has no rows.
- Return `200` with `{"items":[]}` for empty rankings/search results.

Required query rules:

- Test history joins `test_attempts.parquet` to `ci_runs.parquet` by `run_id`.
- Test failures joins `test_failures.parquet`, `test_attempts.parquet`, and `ci_runs.parquet`.
- Test fixtures joins `test_fixture_links.parquet`, `fixture_attempts.parquet`, and `fixture_catalog.parquet`.
- Fixture summary aggregates `fixture_attempts.parquet`.
- Fixture dependents groups `test_fixture_links.parquet` by `test_id`.
- Slow tests rank by `quantile_cont(test_duration_ms, 0.95)`.
- Slow fixtures rank by `quantile_cont(duration_ms, 0.95)`.
- Suite health reads `suite_daily_stats.parquet`.

- [ ] **Step 3: Register all routes**

Add the approved routes to `internal/httpapi/server.go`.

- [ ] **Step 4: Verify**

Run:

```bash
go test ./...
```

Expected: all backend tests pass.

## Task 7: Scaffold Next.js Frontend

**Files:**
- Create all files under `web/` listed in File Structure.

- [ ] **Step 1: Create frontend package files**

Create `web/package.json`:

```json
{
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "lint": "next lint"
  },
  "dependencies": {
    "next": "latest",
    "react": "latest",
    "react-dom": "latest"
  },
  "devDependencies": {
    "@types/node": "latest",
    "@types/react": "latest",
    "@types/react-dom": "latest",
    "typescript": "latest"
  }
}
```

Create `web/next.config.ts`:

```ts
import type { NextConfig } from "next";

const nextConfig: NextConfig = {};

export default nextConfig;
```

Create `web/tsconfig.json` with standard strict Next.js settings.

- [ ] **Step 2: Create typed API client**

Create `web/lib/api.ts`:

```ts
const API_BASE = process.env.NEXT_PUBLIC_API_BASE ?? "http://localhost:8080";

export async function getJSON<T>(path: string): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, { cache: "no-store" });
  if (!response.ok) {
    throw new Error(`API ${path} failed with ${response.status}`);
  }
  return response.json() as Promise<T>;
}
```

- [ ] **Step 3: Create global layout and CSS**

Create the PRP CI Explorer application shell and design tokens in `web/app/layout.tsx`, `web/app/globals.css`, `web/components/AppShell.tsx`, and `web/components/TopBar.tsx`.

Use `web_design/stitch_ci_test_explorer/screen.png` as the dashboard reference, `web_design/stitch_ci_test_explorer-2/screen.png` as the tests table reference, `web_design/stitch_ci_test_explorer-3/screen.png` as the test detail reference, and `web_design/stitch_ci_test_explorer-4/screen.png` as the fixture detail reference.

Implement these visual rules:

- Fixed 240px left sidebar on desktop.
- Sticky 56px top bar in the content area.
- Dark technical palette: background `#020617`, card/table surface `#0F172A`, elevated surface `#1E293B`, outline `#334155`, primary cyan `#38BDF8`, error salmon/red, fixture impact amber.
- Compact data density with 4px spacing base, 8px table row vertical padding, 24px desktop page padding.
- `Inter` for interface text and `JetBrains Mono` for test IDs, package names, commit SHAs, durations, and error signatures.
- Primary navigation items: Dashboard, Tests, Fixtures. Do not make Test Detail a sidebar item.
- Secondary chrome like Run Suite, notifications, docs, support, and avatar is non-functional in the first version.
- Mobile layout collapses to a single column and turns wide tables into horizontally scrollable tables before any card-list rewrite.

Create `web/components/AppShell.tsx`:

```tsx
import Link from "next/link";
import type { ReactNode } from "react";

const navItems = [
  { href: "/", label: "Dashboard" },
  { href: "/tests", label: "Tests" },
  { href: "/fixtures", label: "Fixtures" },
];

export function AppShell({ children }: { children: ReactNode }) {
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark">CI</div>
          <div>
            <div className="brand-name">PRP CI Explorer</div>
            <div className="brand-subtitle">CI/CD Intelligence</div>
          </div>
        </div>
        <nav className="sidebar-nav">
          {navItems.map((item) => (
            <Link key={item.href} href={item.href} className="sidebar-link">
              {item.label}
            </Link>
          ))}
        </nav>
        <button className="refresh-button" type="button">Refresh Metrics</button>
      </aside>
      <div className="content-shell">{children}</div>
    </div>
  );
}
```

Create `web/components/TopBar.tsx`:

```tsx
type TopBarProps = {
  searchPlaceholder: string;
};

export function TopBar({ searchPlaceholder }: TopBarProps) {
  return (
    <header className="topbar">
      <div className="topbar-title">PRP CI Explorer</div>
      <nav className="pipeline-tabs" aria-label="Pipeline filters">
        <span className="pipeline-tab active">All Pipelines</span>
        <span className="pipeline-tab">Nightly</span>
        <span className="pipeline-tab">Staging</span>
      </nav>
      <input className="topbar-search" placeholder={searchPlaceholder} />
      <button className="run-suite-button" type="button">Run Suite</button>
    </header>
  );
}
```

- [ ] **Step 4: Verify frontend install/build**

Run:

```bash
cd web
npm install
npm run build
```

Expected: Next.js production build succeeds.

## Task 8: Build Frontend Pages Against Mock Backend

**Files:**
- Modify: `web/app/page.tsx`
- Modify: `web/app/tests/page.tsx`
- Modify: `web/app/tests/[testId]/page.tsx`
- Modify: `web/app/fixtures/page.tsx`
- Modify: `web/app/fixtures/[fixtureId]/page.tsx`
- Modify: `web/components/*.tsx`
- Modify: `web/lib/types.ts`

- [ ] **Step 1: Define response types**

Create types for:

- dashboard health rows
- ranking items
- test search items
- test summary
- test history item
- fixture summary
- fixture dependent item

- [ ] **Step 2: Implement reusable components**

Create:

- `MetricCard` for summary metrics.
- `DataTable` for simple table rendering.
- `StatusPill` for pass/fail/skip/timeout status.
- `Duration` for milliseconds formatting.
- `FilterBar` for dense search/select controls above ranking tables.
- `BuildTimeline` for dashboard pass/fail/fixture stacked bars.
- `TrendBars` for execution duration/status bars on detail pages.
- `EmptyState` for valid empty result sets.

Use these implementation constraints:

- Tables truncate long test names, package names, and error messages with ellipses.
- Status color mapping is pass/cyan, fail/error, timeout/amber, fixture impact/amber-blue accent depending on context.
- Metric cards include a primary value, label, optional trend text, and optional semantic left border.
- Chart components can be CSS-only bar charts for the first version. Do not add a charting dependency unless CSS bars cannot represent the required data.

- [ ] **Step 3: Implement Dashboard**

`web/app/page.tsx` should call:

- `/api/dashboard/suite-health`
- `/api/rankings/failure-prone-tests?limit=5`
- `/api/rankings/failure-prone-fixtures?limit=5`

Show:

- pass rate
- test-owned failures
- fixture-impacted attempts
- slowest/problem areas
- suite health trend as compact stacked bars, matching the dashboard mockup
- worst fixtures card
- recent regressions table

- [ ] **Step 4: Implement Tests page**

`web/app/tests/page.tsx` should call:

- `/api/rankings/failure-prone-tests`
- `/api/rankings/slow-tests`
- `/api/rankings/fixture-impacted-tests`

Show a single dense table matching the tests mockup, with filters for text, branch, and time range. Owner can be added later when the API supports it.

Columns:

- display name
- package
- failure rate
- fixture impact
- p95 duration
- last failed
- last seen

Rows link to `/tests/{test_id}`.

- [ ] **Step 5: Implement Test detail page**

`web/app/tests/[testId]/page.tsx` should call:

- `/api/tests/{testId}/summary`
- `/api/tests/{testId}/history`
- `/api/tests/{testId}/failures`
- `/api/tests/{testId}/fixtures`

Show:

- intrinsic duration percentiles
- pass/test-failure/fixture-impact rates
- execution history trend bars
- recent attempt table with CI links
- failure signatures
- fixture dependencies
- action buttons for CI job and source can render when URLs are available; otherwise hide them

- [ ] **Step 6: Implement Fixtures pages**

`web/app/fixtures/page.tsx` should show slow and failure-prone fixture rankings.

`web/app/fixtures/[fixtureId]/page.tsx` should call:

- `/api/fixtures/{fixtureId}/summary`
- `/api/fixtures/{fixtureId}/history`
- `/api/fixtures/{fixtureId}/dependents`
- `/api/fixtures/{fixtureId}/failures`

Show duration, failure rate, dependents, failures, and CI links.

Fixture detail should match the fixture mockup structure:

- header with fixture display name and degraded/pass status
- setup duration metric
- failure rate metric
- impacted tests metric
- setup duration trend bars
- recent failures table
- top impacted dependent tests table

- [ ] **Step 7: Verify full stack manually**

Terminal 1:

```bash
go run ./cmd/mockdata -out devdata/mock
go run ./cmd/ci-explorer
```

Terminal 2:

```bash
cd web
npm run dev
```

Open:

```text
http://localhost:3000
```

Expected:

- Dashboard loads with mock data.
- Tests page links to test detail pages.
- Fixtures page links to fixture detail pages.
- CI links point to GitHub URLs from mock data.

## Task 9: Final Verification and Documentation

**Files:**
- Create: `README.md`

- [ ] **Step 1: Add README**

Create `README.md` with:

```markdown
# PRP CI Explorer

Local CI test analytics for one repository at a time.

## Development

Generate mock parquet files:

```bash
go run ./cmd/mockdata -out devdata/mock
```

Run backend:

```bash
go run ./cmd/ci-explorer
```

Run frontend:

```bash
cd web
npm install
npm run dev
```

Backend defaults:

- `CI_EXPLORER_DATA_DIR=devdata/mock`
- `CI_EXPLORER_ADDR=:8080`
- `CI_EXPLORER_DEFAULT_BRANCH=main`

Frontend default:

- `NEXT_PUBLIC_API_BASE=http://localhost:8080`

## Data Contract

The app reads parquet files described in `docs/superpowers/specs/2026-05-29-ci-test-explorer-design.md`.
```

- [ ] **Step 2: Run backend verification**

Run:

```bash
go run ./cmd/mockdata -out devdata/mock
go test ./...
```

Expected: all backend tests pass.

- [ ] **Step 3: Run frontend verification**

Run:

```bash
cd web
npm run build
```

Expected: production build succeeds.

- [ ] **Step 4: Smoke API endpoints**

With backend running:

```bash
curl -s http://localhost:8080/api/health
curl -s http://localhost:8080/api/tests/search?q=Login
curl -s http://localhost:8080/api/fixtures/search?q=postgres
```

Expected:

```text
{"ok":true}
```

The search responses should contain mock test and fixture records.

## Self-Review Checklist

- Mock parquet generation exists and covers every required read model.
- Backend validates required parquet files and columns at startup.
- API uses `test_duration_ms` for test timing, not `wall_duration_ms`.
- Fixture impact is modeled separately from test-owned failures.
- UI links out to CI URLs instead of serving raw logs.
- Default filters are `main` and last 30 days.
- Missing entities return `404`; empty rankings return `200` with empty arrays.
- No real transform pipeline is included.
- No commit steps are included because the workspace is not a git repository.
