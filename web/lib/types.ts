export type Items<T> = { items: T[] };

export type TestRanking = {
  test_id: string;
  display_name: string;
  package: string;
  owner?: string;
  total_attempts: number;
  test_failure_rate: number;
  fixture_impact_rate: number;
  p95_test_duration_ms: number;
  last_failed?: string;
  last_seen: string;
};

export type FixtureRanking = {
  fixture_id: string;
  display_name: string;
  package: string;
  total_attempts?: number;
  failure_rate?: number;
  p95_duration_ms?: number;
  last_seen?: string;
};

export type SuiteHealth = {
  date: string;
  total_attempts: number;
  passed_attempts: number;
  test_failed_attempts: number;
  fixture_impacted_attempts: number;
  total_test_duration_ms: number;
  total_fixture_duration_ms: number;
};

export type Summary = Record<string, number | string>;
export type Row = Record<string, string | number | boolean | null>;
