export function StatusPill({ status }: { status: string }) {
  const tone = status === "pass" || status === "success" ? "good" : status === "fail" || status === "failure" ? "bad" : "warn";
  return <span className={`status-pill ${tone}`}>{status}</span>;
}
