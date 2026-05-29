package data

type parquetFile struct {
	Name     string
	Columns  []string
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
