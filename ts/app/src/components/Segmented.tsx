import type { ReactNode } from "react";

export function Segmented({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div role="group" aria-label={label} className="inline-flex gap-0.5 rounded-lg bg-pill p-0.5">
      {children}
    </div>
  );
}

export function segmentClass(active: boolean) {
  const tone = active ? "bg-surface text-ink ring-1 ring-line-input" : "text-muted hover:text-ink";
  return `inline-flex h-8 cursor-pointer items-center rounded-md px-3 text-caption font-medium no-underline ${tone}`;
}
