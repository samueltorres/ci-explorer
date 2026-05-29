export function formatDuration(ms: number | string | null | undefined): string {
  const value = Number(ms ?? 0);
  if (value >= 60000) return `${Math.floor(value / 60000)}m ${Math.round((value % 60000) / 1000)}s`;
  if (value >= 1000) return `${(value / 1000).toFixed(1)}s`;
  return `${Math.round(value)}ms`;
}

export function Duration({ ms }: { ms: number | string | null | undefined }) {
  return <span className="mono">{formatDuration(ms)}</span>;
}
