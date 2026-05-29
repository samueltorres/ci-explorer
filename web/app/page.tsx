import Link from "next/link";
import { BuildTimeline } from "@/components/BuildTimeline";
import { DataTable, RowLink } from "@/components/DataTable";
import { Duration } from "@/components/Duration";
import { EmptyState } from "@/components/EmptyState";
import { MetricCard } from "@/components/MetricCard";
import { TopBar } from "@/components/TopBar";
import { getJSON } from "@/lib/api";
import type { FixtureRanking, Items, SuiteHealth, TestRanking } from "@/lib/types";

export default async function DashboardPage() {
  const [suite, tests, fixtures] = await Promise.all([
    getJSON<Items<SuiteHealth>>("/api/dashboard/suite-health"),
    getJSON<Items<TestRanking>>("/api/rankings/failure-prone-tests?limit=5"),
    getJSON<Items<FixtureRanking>>("/api/rankings/failure-prone-fixtures?limit=5"),
  ]);
  const totals = suite.items.reduce((acc, row) => {
    acc.total += Number(row.total_attempts);
    acc.passed += Number(row.passed_attempts);
    acc.failed += Number(row.test_failed_attempts);
    acc.fixture += Number(row.fixture_impacted_attempts);
    acc.duration += Number(row.total_test_duration_ms);
    return acc;
  }, { total: 0, passed: 0, failed: 0, fixture: 0, duration: 0 });
  const passRate = totals.total ? (totals.passed / totals.total) * 100 : 0;

  return (
    <>
      <TopBar searchPlaceholder="Search tests, suites..." />
      <main className="page">
        <div className="page-heading">
          <div>
            <h1>Suite Health Overview</h1>
            <p>Metrics for the configured repository and default branch.</p>
          </div>
          <div className="range-tabs"><span>Last 30d</span></div>
        </div>
        <div className="metric-grid">
          <MetricCard label="Overall Pass Rate" value={`${passRate.toFixed(1)}%`} tone="good" />
          <MetricCard label="Test-Owned Failures" value={`${totals.failed}`} tone="bad" />
          <MetricCard label="Fixture-Impacted" value={`${totals.fixture}`} tone="warn" />
          <MetricCard label="Total Test Runtime" value={<Duration ms={totals.duration} />} />
        </div>
        <div className="dashboard-grid">
          <section className="panel wide">
            <div className="panel-title">Suite Health Trend</div>
            {suite.items.length ? <BuildTimeline rows={suite.items} /> : <EmptyState label="No suite health data" />}
          </section>
          <section className="panel">
            <div className="panel-title">Worst Fixtures</div>
            <ul className="stack-list">
              {fixtures.items.map((fixture) => (
                <li key={fixture.fixture_id}>
                  <Link href={`/fixtures/${fixture.fixture_id}`}>{fixture.display_name}</Link>
                  <span>{(Number(fixture.failure_rate) * 100).toFixed(1)}% fail</span>
                </li>
              ))}
            </ul>
          </section>
        </div>
        <section className="panel">
          <div className="panel-title">Recent Regressions</div>
          <DataTable
            headers={["Test", "Package", "Failure Rate", "Fixture Impact", "p95 Duration", "Last Seen"]}
            rows={tests.items.map((test) => [
              <RowLink key="name" href={`/tests/${test.test_id}`}>{test.display_name}</RowLink>,
              test.package,
              `${(Number(test.test_failure_rate) * 100).toFixed(1)}%`,
              `${(Number(test.fixture_impact_rate) * 100).toFixed(1)}%`,
              <Duration key="duration" ms={test.p95_test_duration_ms} />,
              String(test.last_seen),
            ])}
          />
        </section>
      </main>
    </>
  );
}
