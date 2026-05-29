import type { Row } from "@/lib/types";

export function TrendBars({ rows, durationKey = "duration_ms" }: { rows: Row[]; durationKey?: string }) {
  const max = Math.max(...rows.map((row) => Number(row[durationKey] ?? 0)), 1);
  return (
    <div className="trend-bars">
      {rows.slice().reverse().map((row, i) => {
        const status = String(row.status ?? "unknown");
        const height = Math.max((Number(row[durationKey] ?? 0) / max) * 100, 10);
        return <span key={i} className={`trend-bar ${status}`} style={{ height: `${height}%` }} title={`${status} ${row.started_at ?? ""}`} />;
      })}
    </div>
  );
}
