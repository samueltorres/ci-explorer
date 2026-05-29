import Link from "next/link";
import { DataTable, RowLink } from "@/components/DataTable";
import { Duration } from "@/components/Duration";
import { TopBar } from "@/components/TopBar";
import { getJSON, withQuery } from "@/lib/api";
import type { FixtureRanking, Items } from "@/lib/types";

type FixtureSearchParams = Promise<Record<string, string | string[] | undefined>>;

export default async function FixturesPage({ searchParams }: { searchParams: FixtureSearchParams }) {
  const params = await searchParams;
  const q = Array.isArray(params.q) ? params.q[0] : params.q;
  const path = q ? withQuery("/api/fixtures/search", { q }) : "/api/rankings/failure-prone-fixtures";
  const fixtures = await getJSON<Items<FixtureRanking>>(path);
  return (
    <>
      <TopBar searchPlaceholder="Search fixtures..." />
      <main className="page">
        <form className="filter-bar">
          <input name="q" defaultValue={q ?? ""} placeholder="Filter by fixture or package..." />
          <button type="submit">Apply</button>
          <Link href="/fixtures">Reset</Link>
        </form>
        <section className="panel flush">
          <DataTable
            headers={["Fixture", "Package", "Failure Rate", "p95 Duration", "Last Seen"]}
            rows={fixtures.items.map((fixture) => [
              <RowLink key="name" href={`/fixtures/${fixture.fixture_id}`}>{fixture.display_name}</RowLink>,
              fixture.package,
              fixture.failure_rate === undefined ? "-" : `${(Number(fixture.failure_rate) * 100).toFixed(1)}%`,
              fixture.p95_duration_ms === undefined ? "-" : <Duration key="duration" ms={fixture.p95_duration_ms} />,
              fixture.last_seen ? String(fixture.last_seen) : "-",
            ])}
          />
        </section>
      </main>
    </>
  );
}
