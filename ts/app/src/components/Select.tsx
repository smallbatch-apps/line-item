import type { SelectHTMLAttributes } from "react";

// The browser's own arrow sits flush against the edge and ignores padding,
// so it's hidden and drawn here instead.
export function Select({ className = "", ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <span className="relative inline-flex">
      <select className={`h-9 cursor-pointer appearance-none rounded-lg border border-line-input bg-surface pr-9 pl-3 text-sm font-normal text-ink ${className}`} {...props} />
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true" className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-muted">
        <path d="M6 9l6 6 6-6" />
      </svg>
    </span>
  );
}
