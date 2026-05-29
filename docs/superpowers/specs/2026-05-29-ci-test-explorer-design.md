# PRP CI Explorer Design

## Goal

Build PRP CI Explorer, a local/private tool for exploring CI test health for one repository at a time.
The tool helps investigate flaky tests, identify the worst tests and fixtures, and monitor suite health trends.

The app does not parse raw `go test -json` output or transform raw logs. It reads precomputed parquet read models produced by a separate transformation pipeline.

## Product Scope

The first version supports three workflows:

1. Test investigation: search a test, inspect pass/fail history, intrinsic duration, fixture impact, recent failures, and links to CI runs/jobs.
2. Worst-test exploration: rank tests by test-owned failure rate, fixture impact rate, flakiness, slow intrinsic duration, and recent failures.
3. Suite health: view trends for pass rate, test-owned failures, fixture-caused failures, runtime, slow packages, and fixture health.

Fixtures are first-class entities. A fixture has its own page with duration trends, failure rate, affected tests, failed attempts, and CI links.

Test timings must exclude shared fixture time by default. Fixture cost and fixture-caused failures are shown separately.

## Architecture

The system has two main pieces:

- Go backend: validates parquet schemas, opens DuckDB, runs analytical queries, and exposes use-case-focused HTTP APIs.
- Next.js frontend: provides dashboard, ranking, search, test detail, and fixture detail views.

The backend reads from a configured local parquet data directory. DuckDB queries parquet files directly.

The transformation pipeline is outside this app. It owns parsing raw logs, deriving stable read models, and writing parquet files that match this contract.

## Parquet Read Models

### `ci_runs.parquet`

One row per CI job/run unit that can contain test attempts.

```text
run_id
repo
branch
commit_sha
commit_url
workflow_name
job_name
run_number
attempt_number
runner_label
started_at
finished_at
duration_ms
status              -- success | failure | cancelled | timed_out | unknown
run_url
job_url
```

### `test_catalog.parquet`

One row per stable test identity.

```text
test_id
repo
module
package
test_name
subtest_path
display_name
first_seen_at
last_seen_at
owner
tags
```

`test_id` represents `repo + module + package + test_name + subtest_path`.

### `test_attempts.parquet`

One row per test execution attempt.

```text
attempt_id
test_id
run_id
module
package
test_name
subtest_path
started_at
finished_at
wall_duration_ms
test_duration_ms
fixture_duration_ms
status                  -- pass | fail | skip | timeout | panic | unknown
outcome_reason          -- test_failure | fixture_failure | timeout | panic | skipped | passed | unknown
blocked_by_fixture_failure
branch
commit_sha
```

`test_duration_ms` is the default duration used in test rankings and charts. It excludes shared fixture time.

`wall_duration_ms` preserves the observed elapsed time when available.

### `test_failures.parquet`

One row per failed test attempt where the test itself is implicated.

```text
failure_id
attempt_id
test_id
run_id
failed_at
failure_category        -- assertion | timeout | panic | race | compile | unknown
failure_signature
error_message
```

Fixture-caused failures should not be duplicated here unless the test itself is also implicated.

### `fixture_catalog.parquet`

One row per stable fixture identity.

```text
fixture_id
repo
module
package
fixture_name
fixture_scope           -- run | job | package | test | unknown
display_name
first_seen_at
last_seen_at
owner
tags
```

### `fixture_attempts.parquet`

One row per fixture execution.

```text
fixture_attempt_id
fixture_id
run_id
module
package
started_at
finished_at
duration_ms
status                  -- pass | fail | skip | timeout | unknown
failure_category
failure_signature
error_message
```

### `test_fixture_links.parquet`

One row per relationship between a test attempt and a fixture attempt.

```text
attempt_id
test_id
fixture_attempt_id
fixture_id
relationship            -- required | optional | inferred
impact                  -- none | delayed | blocked | failed
allocated_duration_ms
```

This table drives fixture impact reporting and fixture-dependent test pages.

### `suite_daily_stats.parquet`

Optional pre-aggregation for fast dashboard loads.

```text
date
repo
branch
module
package
total_attempts
passed_attempts
test_failed_attempts
fixture_impacted_attempts
skipped_attempts
p50_test_duration_ms
p95_test_duration_ms
p99_test_duration_ms
total_test_duration_ms
total_fixture_duration_ms
```

If this file is missing, dashboard endpoints can fall back to aggregating `test_attempts.parquet`.

## API Design

The backend exposes use-case APIs, not generic table APIs.

Most endpoints support these filters:

```text
branch
from
to
module
package
status
limit
offset
```

Defaults:

- `branch=main`
- time range is the last 30 days

### Search and Navigation

```text
GET /api/tests/search?q=&module=&package=&limit=
GET /api/fixtures/search?q=&module=&package=&limit=
GET /api/modules
GET /api/packages?module=
```

### Test Investigation

```text
GET /api/tests/{test_id}/summary
GET /api/tests/{test_id}/history
GET /api/tests/{test_id}/failures
GET /api/tests/{test_id}/fixtures
```

Summary returns total attempts, pass rate, test-owned failure rate, fixture impact rate, p50/p95/p99 `test_duration_ms`, trend versus previous period, first seen, and last seen.

History returns attempts joined to CI context, including status, outcome reason, durations, branch, commit, workflow/job, `run_url`, and `job_url`.

Failures returns test-owned failures from `test_failures.parquet`, joined to attempt/run context.

Fixtures returns linked fixture attempts and impact for that test.

### Fixture Investigation

```text
GET /api/fixtures/{fixture_id}/summary
GET /api/fixtures/{fixture_id}/history
GET /api/fixtures/{fixture_id}/dependents
GET /api/fixtures/{fixture_id}/failures
```

Dependents shows tests affected by the fixture, with counts for delayed, blocked, and failed impact.

### Rankings

```text
GET /api/rankings/flaky-tests
GET /api/rankings/slow-tests
GET /api/rankings/failure-prone-tests
GET /api/rankings/fixture-impacted-tests
GET /api/rankings/slow-fixtures
GET /api/rankings/failure-prone-fixtures
```

### Suite Health

```text
GET /api/dashboard/suite-health
GET /api/dashboard/package-health
GET /api/dashboard/fixture-health
```

Dashboard endpoints should prefer `suite_daily_stats.parquet` when available and fall back to aggregating attempt-level read models.

## UI Structure

The Next.js frontend has four main areas:

1. Dashboard: suite health trend, test-owned versus fixture-caused failures, slowest packages, worst fixtures, and recent regressions.
2. Tests: searchable/rankable table with failure rate, fixture impact rate, p95 intrinsic duration, last failed, and last seen.
3. Test detail: history chart, recent attempts table, failure signatures, fixture dependencies, and CI job/run links.
4. Fixtures: fixture rankings and fixture detail pages with duration, failure rate, affected tests, and recent failed attempts.

The UI links to CI for deeper logs using `run_url` and `job_url`. The first version does not serve raw log slices.

## Backend Behavior

On startup, the Go service:

1. Loads config for the parquet data directory and defaults.
2. Validates required files and columns.
3. Opens DuckDB.
4. Starts the HTTP API.

Required files:

- `ci_runs.parquet`
- `test_catalog.parquet`
- `test_attempts.parquet`
- `test_failures.parquet`
- `fixture_catalog.parquet`
- `fixture_attempts.parquet`
- `test_fixture_links.parquet`

Optional files:

- `suite_daily_stats.parquet`

## Error Handling

- Missing required parquet file: fail startup with the file name.
- Missing optional parquet file: warn and use fallback query behavior.
- Missing required column: fail startup with file and column details.
- Unknown `test_id` or `fixture_id`: return `404`.
- Invalid filters or date ranges: return `400`.
- DuckDB query failure: return `500` with sanitized error and log query context.
- Empty results: return `200` with empty arrays and zeroed summaries.

## Testing Strategy

Backend tests use tiny parquet fixtures and DuckDB queries directly.

Each endpoint should have:

- one happy-path test
- one empty-result test
- one invalid-filter or missing-entity test where relevant

Frontend tests can stay light initially:

- ranking table rendering with mocked API data
- test detail page rendering with mocked API data
- fixture detail page rendering with mocked API data
- one smoke path for dashboard loading

## Non-Goals For First Version

- Raw log slicing or log storage.
- Multi-repository navigation.
- User accounts or hosted deployment.
- Owning the raw Go test JSON transformation pipeline.
- Writing back annotations to GitHub.
