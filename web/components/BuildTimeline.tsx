import type { SuiteHealth } from "@/lib/types";

export function BuildTimeline({ rows }: { rows: SuiteHealth[] }) {
  return (
    <div className="timeline">
      {rows.map((row) => {
        const total = Math.max(Number(row.total_attempts), 1);
        const pass = (Number(row.passed_attempts) / total) * 100;
        const fail = (Number(row.test_failed_attempts) / total) * 100;
        const fixture = (Number(row.fixture_impacted_attempts) / total) * 100;
        return (
          <div className="timeline-bar" key={row.date} title={row.date}>
            <span className="bar-pass" style={{ height: `${Math.max(pass, 4)}%` }} />
            <span className="bar-fail" style={{ height: `${Math.max(fail, 2)}%` }} />
            <span className="bar-fixture" style={{ height: `${Math.max(fixture, 2)}%` }} />
          </div>
        );
      })}
    </div>
  );
}
