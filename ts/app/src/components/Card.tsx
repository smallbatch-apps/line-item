import type { ReactNode } from "react";

type Props = {
  title: string;
  aside?: ReactNode;
  // flush removes the body padding, for tables that run edge to edge.
  flush?: boolean;
  children: ReactNode;
};

export function Card({ title, aside, flush = false, children }: Props) {
  return (
    <section className="flex flex-col rounded-xl border border-line bg-surface">
      <div className="flex flex-wrap items-baseline justify-between gap-2 px-6 pt-5 pb-4">
        <h2 className="text-section font-semibold">{title}</h2>
        {aside && <span className="text-caption text-muted">{aside}</span>}
      </div>
      <div className={flush ? "" : "px-6 pb-6"}>{children}</div>
    </section>
  );
}
