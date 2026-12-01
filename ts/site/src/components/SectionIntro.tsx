import type { ReactNode } from "react";

export function SectionIntro({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="flex max-w-215 flex-col gap-3">
      <h2 className="text-section font-bold tracking-tight">{title}</h2>
      <p className="text-lg leading-relaxed text-muted">{children}</p>
    </div>
  );
}
