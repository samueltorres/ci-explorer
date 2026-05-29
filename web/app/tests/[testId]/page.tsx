import { DataTable } from "@/components/DataTable";
import { Duration } from "@/components/Duration";
import { MetricCard } from "@/components/MetricCard";
import { StatusPill } from "@/components/StatusPill";
import { TopBar } from "@/components/TopBar";
import { TrendBars } from "@/components/TrendBars";
import { getJSON } from "@/lib/api";
import type { Items, Row, Summary } from "@/lib/types";

export default async function TestDetailPage({ params }: { params: Promise<{ testId: string }> }) {
  const { testId } = await params;
  const [summary, history, failures, fixtures] = await Promise.all([
    getJSON<Summary>(`/api/tests/${testId}/summary`),
    getJSON<Items<Row>>(`/api/tests/${testId}/history`),
    getJSON<Items<Row>>(`/api/tests/${testId}/failures`),
    getJSON<Items<Row>>(`/api/tests/${testId}/fixtures`),
  ]);
  return (
    <>
      <TopBar searchPlaceholder="Search tests..." />
      <main className="page">
        <div className="detail-heading">
          <div>
            <span className="status-pill bad">TEST</span>
            <h1>{String(summary.display_name ?? testId)}</h1>
            <p>{String(summary.package ?? "")} · owner {String(summary.owner ?? "unknown")}</p>
          </div>
        </div>
        <div className="detail-grid">
          <section className="panel wide">
            <div className="panel-title">Execution History</div>
            <TrendBars rows={history.items} durationKey="test_duration_ms" />
          </section>
          <div className="side-metrics">
            <MetricCard label="Pass Rate" value={`${(Number(summary.pass_rate) * 100).toFixed(1)}%`} />
            <MetricCard label="Fixture Impact" value={`${(Number(summary.fixture_impact_rate) * 100).toFixed(1)}%`} tone="warn" />
            <MetricCard label="p95 Test Duration" value={`${summary.p95_test_duration_ms}ms`} />
          </div>
        </div>
        <div className="two-col">
          <section className="panel">
            <div className="panel-title">Recent Executions</div>
            <DataTable
              headers={["Status", "Started", "Duration", "Branch", "CI"]}
              rows={history.items.map((row) => [
                <StatusPill key="status" status={String(row.status)} />,
                String(row.started_at),
                <Duration key="duration" ms={Number(row.test_duration_ms)} />,
                String(row.branch),
                row.job_url ? <a key="ci" href={String(row.job_url)}>Open job</a> : "",
              ])}
            />
          </section>
          <section className="panel">
            <div className="panel-title">Fixture Dependencies</div>
            <DataTable
              headers={["Fixture", "Impact", "Duration", "Status"]}
              rows={fixtures.items.map((row) => [
                String(row.display_name),
                String(row.impact),
                <Duration key="duration" ms={Number(row.allocated_duration_ms)} />,
                <StatusPill key="status" status={String(row.status)} />,
              ])}
            />
          </section>
        </div>
        <section className="panel">
          <div className="panel-title">Failure Signatures</div>
          <DataTable headers={["Category", "Signature", "Message"]} rows={failures.items.map((row) => [String(row.failure_category), String(row.failure_signature), String(row.error_message)])} />
        </section>
      </main>
    </>
  );
}
