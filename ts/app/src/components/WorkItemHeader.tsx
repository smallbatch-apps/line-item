import type { WorkItemDetail } from "@/lib/types";
import { StatusPill } from "./StatusPill";

export function WorkItemHeader({ item }: { item: WorkItemDetail }) {
  return (
    <header className="flex flex-wrap items-start justify-between gap-4">
      <div className="flex flex-col gap-2.5">
        {item.title && (
          <div className="flex flex-wrap items-center gap-3">
            <span className="num text-sm text-muted">{item.key}</span>
            <StatusPill status={item.status} />
          </div>
        )}
        <h1 className={`text-title font-bold tracking-tight ${item.title ? "" : "num"}`}>{item.title || item.key}</h1>
      </div>
      {item.url && (
        <a href={item.url} target="_blank" rel="noreferrer" className="inline-flex h-10 items-center gap-2 rounded-lg border border-line-input bg-surface px-3.5 text-sm font-medium text-ink no-underline hover:bg-hover hover:text-ink">
          Open in tracker
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <path d="M14 4h6v6M20 4l-9 9M18 14v6H4V6h6" />
          </svg>
        </a>
      )}
    </header>
  );
}
