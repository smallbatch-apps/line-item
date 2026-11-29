import type { ReactNode } from "react";

export function ReadOnlyField({ label, value, mono = false }: { label: ReactNode; value: string; mono?: boolean }) {
  return (
    <label className="flex grow basis-60 flex-col gap-1.5 text-caption font-medium text-ink-2">
      {label}
      <input readOnly value={value} className={`h-11 rounded-lg border border-line bg-surface-muted px-3.5 text-ink ${mono ? "num text-sm" : "text-sm"}`} />
    </label>
  );
}
