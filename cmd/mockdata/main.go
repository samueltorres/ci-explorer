package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/marcboeker/go-duckdb/v2"
)

type testDef struct {
	ID, Package, Name, Subtest, DisplayName, Owner, Tags string
	BaseMS, FixtureMS                                    int
}

type fixtureDef struct {
	ID, Package, Name, DisplayName, Owner, Tags string
	BaseMS                                      int
}

var tests = []testDef{
	{"test-auth-login", "internal/auth", "TestLogin", "", "internal/auth TestLogin", "platform", "auth,critical", 820, 1600},
	{"test-payments-retry", "internal/payments", "TestRetry", "case=timeout", "internal/payments TestRetry/case=timeout", "payments", "flaky", 1350, 1200},
	{"test-api-list", "internal/api", "TestList", "", "internal/api TestList", "api", "slow", 9200, 0},
	{"test-reports-export", "internal/reports", "TestExportPDF", "", "internal/reports TestExportPDF", "reports", "slow,fixture", 3600, 900},
	{"test-cache-invalidation", "internal/cache", "TestInvalidation", "parallel=true", "internal/cache TestInvalidation/parallel=true", "platform", "cache", 480, 700},
	{"test-webhook-refund", "internal/payments", "TestRefundWebhook", "", "internal/payments TestRefundWebhook", "payments", "webhook,flaky", 1900, 1200},
}

var fixtures = []fixtureDef{
	{"fixture-db", "internal/payments", "postgres fixture", "internal/payments postgres fixture", "platform", "db,slow", 1400},
	{"fixture-auth-server", "internal/auth", "auth server fixture", "internal/auth auth server fixture", "platform", "auth", 1600},
	{"fixture-redis", "internal/cache", "redis fixture", "internal/cache redis fixture", "platform", "cache", 700},
	{"fixture-pdf-renderer", "internal/reports", "pdf renderer fixture", "internal/reports pdf renderer fixture", "reports", "renderer,slow", 900},
}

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

	if err := writeAll(context.Background(), db, *out); err != nil {
		panic(err)
	}
	fmt.Printf("wrote mock parquet files to %s\n", *out)
}

func writeAll(ctx context.Context, db *sql.DB, out string) error {
	if err := createTables(ctx, db); err != nil {
		return err
	}
	if err := insertCatalogs(ctx, db); err != nil {
		return err
	}
	if err := insertRunsAndAttempts(ctx, db); err != nil {
		return err
	}
	if err := copyParquet(ctx, db, out); err != nil {
		return err
	}
	return nil
}

func createTables(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`CREATE TABLE ci_runs(run_id VARCHAR, repo VARCHAR, branch VARCHAR, commit_sha VARCHAR, commit_url VARCHAR, workflow_name VARCHAR, job_name VARCHAR, run_number INTEGER, attempt_number INTEGER, runner_label VARCHAR, started_at TIMESTAMP, finished_at TIMESTAMP, duration_ms BIGINT, status VARCHAR, run_url VARCHAR, job_url VARCHAR)`,
		`CREATE TABLE test_catalog(test_id VARCHAR, repo VARCHAR, module VARCHAR, package VARCHAR, test_name VARCHAR, subtest_path VARCHAR, display_name VARCHAR, first_seen_at TIMESTAMP, last_seen_at TIMESTAMP, owner VARCHAR, tags VARCHAR)`,
		`CREATE TABLE test_attempts(attempt_id VARCHAR, test_id VARCHAR, run_id VARCHAR, module VARCHAR, package VARCHAR, test_name VARCHAR, subtest_path VARCHAR, started_at TIMESTAMP, finished_at TIMESTAMP, wall_duration_ms BIGINT, test_duration_ms BIGINT, fixture_duration_ms BIGINT, status VARCHAR, outcome_reason VARCHAR, blocked_by_fixture_failure BOOLEAN, branch VARCHAR, commit_sha VARCHAR)`,
		`CREATE TABLE test_failures(failure_id VARCHAR, attempt_id VARCHAR, test_id VARCHAR, run_id VARCHAR, failed_at TIMESTAMP, failure_category VARCHAR, failure_signature VARCHAR, error_message VARCHAR)`,
		`CREATE TABLE fixture_catalog(fixture_id VARCHAR, repo VARCHAR, module VARCHAR, package VARCHAR, fixture_name VARCHAR, fixture_scope VARCHAR, display_name VARCHAR, first_seen_at TIMESTAMP, last_seen_at TIMESTAMP, owner VARCHAR, tags VARCHAR)`,
		`CREATE TABLE fixture_attempts(fixture_attempt_id VARCHAR, fixture_id VARCHAR, run_id VARCHAR, module VARCHAR, package VARCHAR, started_at TIMESTAMP, finished_at TIMESTAMP, duration_ms BIGINT, status VARCHAR, failure_category VARCHAR, failure_signature VARCHAR, error_message VARCHAR)`,
		`CREATE TABLE test_fixture_links(attempt_id VARCHAR, test_id VARCHAR, fixture_attempt_id VARCHAR, fixture_id VARCHAR, relationship VARCHAR, impact VARCHAR, allocated_duration_ms BIGINT)`,
		`CREATE TABLE suite_daily_stats(date DATE, repo VARCHAR, branch VARCHAR, module VARCHAR, package VARCHAR, total_attempts BIGINT, passed_attempts BIGINT, test_failed_attempts BIGINT, fixture_impacted_attempts BIGINT, skipped_attempts BIGINT, p50_test_duration_ms BIGINT, p95_test_duration_ms BIGINT, p99_test_duration_ms BIGINT, total_test_duration_ms BIGINT, total_fixture_duration_ms BIGINT)`,
	}
	for _, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func insertCatalogs(ctx context.Context, db *sql.DB) error {
	for _, test := range tests {
		if _, err := db.ExecContext(ctx, `INSERT INTO test_catalog VALUES (?, 'example/repo', 'github.com/example/repo', ?, ?, ?, ?, TIMESTAMP '2026-04-01', TIMESTAMP '2026-05-29', ?, ?)`, test.ID, test.Package, test.Name, test.Subtest, test.DisplayName, test.Owner, test.Tags); err != nil {
			return err
		}
	}
	for _, fixture := range fixtures {
		if _, err := db.ExecContext(ctx, `INSERT INTO fixture_catalog VALUES (?, 'example/repo', 'github.com/example/repo', ?, ?, 'package', ?, TIMESTAMP '2026-04-01', TIMESTAMP '2026-05-29', ?, ?)`, fixture.ID, fixture.Package, fixture.Name, fixture.DisplayName, fixture.Owner, fixture.Tags); err != nil {
			return err
		}
	}
	return nil
}

func insertRunsAndAttempts(ctx context.Context, db *sql.DB) error {
	start := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	for day := 0; day < 59; day++ {
		branch := "main"
		if day%9 == 0 {
			branch = "feature/payments"
		}
		runID := fmt.Sprintf("run-%03d", day+1)
		commit := fmt.Sprintf("abc%03d", day+1)
		runStart := start.AddDate(0, 0, day)
		status := "success"
		if day%7 == 0 || day%11 == 0 {
			status = "failure"
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO ci_runs VALUES (?, 'example/repo', ?, ?, ?, 'ci', 'test-linux', ?, 1, 'ubuntu-latest', ?, ?, ?, ?, ?, ?)`,
			runID, branch, commit, "https://github.com/example/repo/commit/"+commit, 100+day, runStart, runStart.Add(24*time.Minute), int64(24*time.Minute/time.Millisecond), status, "https://github.com/example/repo/actions/runs/"+fmt.Sprint(day+1), "https://github.com/example/repo/actions/runs/"+fmt.Sprint(day+1)+"/job/1"); err != nil {
			return err
		}

		fixtureAttemptIDs, fixtureDurations, fixtureFailed, err := insertFixtureAttempts(ctx, db, day, runID, runStart)
		if err != nil {
			return err
		}
		if err := insertTestAttempts(ctx, db, day, branch, commit, runID, runStart, fixtureAttemptIDs, fixtureDurations, fixtureFailed); err != nil {
			return err
		}
		if err := insertDailyStats(ctx, db, branch, runStart); err != nil {
			return err
		}
	}
	return nil
}

func insertFixtureAttempts(ctx context.Context, db *sql.DB, day int, runID string, runStart time.Time) (map[string]string, map[string]int, map[string]bool, error) {
	attemptIDs := map[string]string{}
	durations := map[string]int{}
	failed := map[string]bool{}
	for i, fixture := range fixtures {
		attemptID := fmt.Sprintf("fixture-attempt-%03d-%s", day+1, fixture.ID)
		duration := fixture.BaseMS + ((day+i*13)%6)*180
		status, category, signature, message := "pass", "", "", ""
		if fixture.ID == "fixture-db" && (day%10 == 0 || day%17 == 0 || day > 48 && day%3 == 0) {
			status, category, signature, message = "fail", "timeout", "postgres-start-timeout", "postgres fixture did not become ready"
			duration = 9*60*1000 + day*1000
		}
		if fixture.ID == "fixture-pdf-renderer" && day%14 == 0 {
			status, category, signature, message = "timeout", "timeout", "pdf-renderer-deadline", "renderer startup exceeded deadline"
			duration = 45 * 1000
		}
		started := runStart.Add(time.Duration(90+i*20) * time.Second)
		if _, err := db.ExecContext(ctx, `INSERT INTO fixture_attempts VALUES (?, ?, ?, 'github.com/example/repo', ?, ?, ?, ?, ?, ?, ?, ?)`, attemptID, fixture.ID, runID, fixture.Package, started, started.Add(time.Duration(duration)*time.Millisecond), duration, status, category, signature, message); err != nil {
			return nil, nil, nil, err
		}
		attemptIDs[fixture.ID] = attemptID
		durations[fixture.ID] = duration
		failed[fixture.ID] = status != "pass"
	}
	return attemptIDs, durations, failed, nil
}

func insertTestAttempts(ctx context.Context, db *sql.DB, day int, branch, commit, runID string, runStart time.Time, fixtureAttemptIDs map[string]string, fixtureDurations map[string]int, fixtureFailed map[string]bool) error {
	for i, test := range tests {
		fixtureID := fixtureForTest(test.ID)
		fixtureDuration := fixtureDurations[fixtureID]
		started := runStart.Add(time.Duration(5+i) * time.Minute)
		testDuration := test.BaseMS + ((day+i*7)%9)*95
		status, reason, category, signature, message := "pass", "passed", "", "", ""
		blocked := false
		if fixtureID != "" && fixtureFailed[fixtureID] {
			status, reason, blocked = "fail", "fixture_failure", true
		} else if isTestFailure(test.ID, day) {
			status, reason = "fail", "test_failure"
			category, signature, message = failureForTest(test.ID)
		}
		attemptID := fmt.Sprintf("attempt-%03d-%02d", day+1, i+1)
		wallDuration := testDuration + fixtureDuration
		if _, err := db.ExecContext(ctx, `INSERT INTO test_attempts VALUES (?, ?, ?, 'github.com/example/repo', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, attemptID, test.ID, runID, test.Package, test.Name, test.Subtest, started, started.Add(time.Duration(wallDuration)*time.Millisecond), wallDuration, testDuration, fixtureDuration, status, reason, blocked, branch, commit); err != nil {
			return err
		}
		if fixtureID != "" {
			impact := "none"
			if blocked {
				impact = "failed"
			} else if fixtureDuration > 5000 {
				impact = "delayed"
			}
			if _, err := db.ExecContext(ctx, `INSERT INTO test_fixture_links VALUES (?, ?, ?, ?, 'required', ?, ?)`, attemptID, test.ID, fixtureAttemptIDs[fixtureID], fixtureID, impact, fixtureDuration); err != nil {
				return err
			}
		}
		if reason == "test_failure" {
			if _, err := db.ExecContext(ctx, `INSERT INTO test_failures VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, "failure-"+attemptID, attemptID, test.ID, runID, started.Add(time.Duration(wallDuration)*time.Millisecond), category, signature, message); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertDailyStats(ctx context.Context, db *sql.DB, branch string, date time.Time) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO suite_daily_stats
		SELECT started_at::DATE, 'example/repo', branch, module, package,
			count(*),
			sum(CASE WHEN status = 'pass' THEN 1 ELSE 0 END),
			sum(CASE WHEN outcome_reason = 'test_failure' THEN 1 ELSE 0 END),
			sum(CASE WHEN blocked_by_fixture_failure OR outcome_reason = 'fixture_failure' THEN 1 ELSE 0 END),
			sum(CASE WHEN status = 'skip' THEN 1 ELSE 0 END),
			quantile_cont(test_duration_ms, 0.5)::BIGINT,
			quantile_cont(test_duration_ms, 0.95)::BIGINT,
			quantile_cont(test_duration_ms, 0.99)::BIGINT,
			sum(test_duration_ms),
			sum(fixture_duration_ms)
		FROM test_attempts
		WHERE started_at::DATE = ?::DATE AND branch = ?
		GROUP BY started_at::DATE, branch, module, package
	`, date, branch)
	return err
}

func copyParquet(ctx context.Context, db *sql.DB, out string) error {
	tables := []string{"ci_runs", "test_catalog", "test_attempts", "test_failures", "fixture_catalog", "fixture_attempts", "test_fixture_links", "suite_daily_stats"}
	for _, table := range tables {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("COPY %s TO ? (FORMAT PARQUET)", table), filepath.Join(out, table+".parquet")); err != nil {
			return fmt.Errorf("write %s.parquet: %w", table, err)
		}
	}
	return nil
}

func fixtureForTest(testID string) string {
	switch testID {
	case "test-auth-login":
		return "fixture-auth-server"
	case "test-payments-retry", "test-webhook-refund":
		return "fixture-db"
	case "test-reports-export":
		return "fixture-pdf-renderer"
	case "test-cache-invalidation":
		return "fixture-redis"
	default:
		return ""
	}
}

func isTestFailure(testID string, day int) bool {
	switch testID {
	case "test-auth-login":
		return day%13 == 0
	case "test-payments-retry":
		return day%8 == 0
	case "test-api-list":
		return day%17 == 0
	case "test-webhook-refund":
		return day%6 == 0
	default:
		return false
	}
}

func failureForTest(testID string) (string, string, string) {
	switch testID {
	case "test-auth-login":
		return "assertion", "login-token-mismatch", "expected token to be refreshed"
	case "test-payments-retry":
		return "timeout", "payment-gateway-timeout", "gateway retry deadline exceeded"
	case "test-api-list":
		return "timeout", "api-list-deadline", "context deadline exceeded"
	case "test-webhook-refund":
		return "assertion", "refund-webhook-ordering", "refund webhook was processed out of order"
	default:
		return "unknown", "unknown", "unknown failure"
	}
}
