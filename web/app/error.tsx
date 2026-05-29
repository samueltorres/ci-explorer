"use client";

export default function Error({ error, reset }: { error: Error; reset: () => void }) {
  return (
    <main className="page">
      <section className="error-panel">
        <h1>Backend unavailable</h1>
        <p>{error.message}</p>
        <pre>{`go run ./cmd/mockdata -out devdata/mock\ngo run ./cmd/ci-explorer`}</pre>
        <button className="run-suite-button" type="button" onClick={reset}>Try again</button>
      </section>
    </main>
  );
}
