import Link from "next/link";
import { DataTable, RowLink } from "@/components/DataTable";
import { Duration } from "@/components/Duration";
import { TopBar } from "@/components/TopBar";
import { getJSON, withQuery } from "@/lib/api";
import type { Items, TestRanking } from "@/lib/types";

type TestsSearchParams = Promise<Record<string, string | string[] | undefined>>;

function one(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value;
}

function dateRange(days: string | undefined) {
  if (!days || days === "30") return {};
  const to = new Date();
  const from = new Date(to);
  from.setDate(to.getDate() - Number(days));
  return {
    from: from.toISOString().slice(0, 10),
    to: to.toISOString().slice(0, 10),
  };
}

export default async function TestsPage({ searchParams }: { searchParams: TestsSearchParams }) {
  const params = await searchParams;
  const q = one(params.q) ?? "";
  const branch = one(params.branch) ?? "main";
  const days = one(params.days) ?? "30";
  const tests = await getJSON<Items<TestRanking>>(withQuery("/api/tests", { q, branch, limit: "100", ...dateRange(days) }));
  return (
    <>
      <TopBar searchPlaceholder="Search tests..." />
      <main className="page">
        <form className="filter-bar">
          <input name="q" defaultValue={q} placeholder="Filter by name, package, or owner..." />
          <select name="branch" defaultValue={branch}>
            <option value="main">Branch: main</option>
            <option value="feature/payments">Branch: feature/payments</option>
          </select>
          <select name="days" defaultValue={days}>
            <option value="30">Time: 30d</option>
            <option value="60">Time: 60d</option>
          </select>
          <button type="submit">Apply</button>
          <Link href="/tests">Reset</Link>
        </form>
        <section className="panel flush">
          <DataTable
            headers={["Display Name", "Package", "Owner", "Failure Rate", "Fixture Impact", "p95 Duration", "Last Failed", "Last Seen"]}
            rows={tests.items.map((test) => [
              <RowLink key="name" href={`/tests/${test.test_id}`}>{test.display_name}</RowLink>,
              test.package,
              test.owner ?? "",
              `${(Number(test.test_failure_rate) * 100).toFixed(1)}%`,
              `${(Number(test.fixture_impact_rate) * 100).toFixed(1)}%`,
              <Duration key="duration" ms={test.p95_test_duration_ms} />,
              test.last_failed ? String(test.last_failed) : "-",
              String(test.last_seen),
            ])}
          />
        </section>
      </main>
    </>
  );
}
