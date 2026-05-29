"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const active = (href: string) => href === "/" ? pathname === "/" : pathname.startsWith(href);
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark">PRP</div>
          <div>
            <div className="brand-name">PRP CI Explorer</div>
            <div className="brand-subtitle">CI/CD Intelligence</div>
          </div>
        </div>
        <nav className="sidebar-nav">
          <Link href="/" className={`sidebar-link ${active("/") ? "active" : ""}`}>Dashboard</Link>
          <Link href="/tests" className={`sidebar-link ${active("/tests") ? "active" : ""}`}>Tests</Link>
          <Link href="/fixtures" className={`sidebar-link ${active("/fixtures") ? "active" : ""}`}>Fixtures</Link>
        </nav>
        <button className="refresh-button" type="button">Refresh Metrics</button>
      </aside>
      <div className="content-shell">{children}</div>
    </div>
  );
}
