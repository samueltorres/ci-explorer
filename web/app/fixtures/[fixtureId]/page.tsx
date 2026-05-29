import { DataTable, RowLink } from "@/components/DataTable";
import { Duration } from "@/components/Duration";
import { MetricCard } from "@/components/MetricCard";
import { StatusPill } from "@/components/StatusPill";
import { TopBar } from "@/components/TopBar";
import { TrendBars } from "@/components/TrendBars";
import { getJSON } from "@/lib/api";
import type { Items, Row, Summary } from "@/lib/types";

export default async function FixtureDetailPage({ params }: { params: Promise<{ fixtureId: string }> }) {
  const { fixtureId } = await params;
  const [summary, history, dependents, failures] = await Promise.all([
    getJSON<Summary>(`/api/fixtures/${fixtureId}/summary`),
    getJSON<Items<Row>>(`/api/fixtures/${fixtureId}/history`),
    getJSON<Items<Row>>(`/api/fixtures/${fixtureId}/dependents`),
    getJSON<Items<Row>>(`/api/fixtures/${fixtureId}/failures`),
  ]);
  return (
    <>
      <TopBar searchPlaceholder="Search fixtures..." />
      <main className="page">
        <div className="detail-heading">
          <div>
            <span className="status-pill warn">FIXTURE</span>
            <h1>{String(summary.display_name ?? fixtureId)}</h1>
            <p>{String(summary.package ?? "")} · owner {String(summary.owner ?? "unknown")}</p>
          </div>
        </div>
        <div className="metric-grid three">
          <MetricCard label="p95 Setup Duration" value={`${summary.p95_duration_ms}ms`} />
          <MetricCard label="Failure Rate" value={`${(Number(summary.failure_rate) * 100).toFixed(1)}%`} tone="bad" />
          <MetricCard label="Impacted Tests" value={`${summary.impacted_tests}`} tone="warn" />
        </div>
        <section className="panel">
          <div className="panel-title">Setup Duration Trend</div>
          <TrendBars rows={history.items} />
        </section>
        <div className="two-col">
          <section className="panel">
            <div className="panel-title">Recent Failures</div>
            <DataTable headers={["Status", "Execution", "Error", "Time"]} rows={failures.items.map((row) => [<StatusPill key="status" status="fail" />, String(row.fixture_attempt_id), String(row.error_message), String(row.started_at)])} />
          </section>
          <section className="panel">
            <div className="panel-title">Top Impacted Dependent Tests</div>
            <DataTable
              headers={["Test", "Package", "Impacted", "Max Fixture Time"]}
              rows={dependents.items.map((row) => [
                <RowLink key="name" href={`/tests/${row.test_id}`}>{String(row.display_name)}</RowLink>,
                String(row.package),
                String(row.impacted_attempts),
                <Duration key="duration" ms={Number(row.max_allocated_duration_ms)} />,
              ])}
            />
          </section>
        </div>
      </main>
    </>
  );
}
