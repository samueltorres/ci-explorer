export function TopBar({ searchPlaceholder }: { searchPlaceholder: string }) {
  return (
    <header className="topbar">
      <div className="topbar-title">PRP CI Explorer</div>
      <nav className="pipeline-tabs">
        <span className="pipeline-tab active">All Pipelines</span>
        <span className="pipeline-tab">Nightly</span>
        <span className="pipeline-tab">Staging</span>
      </nav>
      <input className="topbar-search" placeholder={searchPlaceholder} />
      <button className="run-suite-button" type="button">Run Suite</button>
    </header>
  );
}
