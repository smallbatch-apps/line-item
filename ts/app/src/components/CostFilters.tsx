"use client";

import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { periods } from "@/lib/periods";
import type { Costs } from "@/lib/types";
import { Segmented, segmentClass } from "./Segmented";

const selectClass = "h-9 rounded-lg border border-line-input bg-surface px-2.5 text-sm text-ink";

export function CostFilters({ period, people, projects }: { period: string; people: Costs["people"]; projects: string[] }) {
  const router = useRouter();
  const pathname = usePathname();
  const params = useSearchParams();
  const href = (name: string, value: string) => {
    const next = new URLSearchParams(params);
    if (value) next.set(name, value);
    else next.delete(name);
    const q = next.toString();
    return q ? `${pathname}?${q}` : pathname;
  };
  return (
    <section aria-label="Filters" className="flex flex-wrap items-center gap-x-8 gap-y-4 rounded-xl border border-line bg-surface px-5 py-4">
      <div className="flex flex-wrap items-center gap-2.5">
        <span className="text-caption font-semibold text-ink-2">Period</span>
        <Segmented label="Period">
          {periods.map((p) => (
            <Link key={p.id} href={href("period", p.id === "30d" ? "" : p.id)} aria-current={p.id === period ? "true" : undefined} className={segmentClass(p.id === period)}>
              {p.label}
            </Link>
          ))}
        </Segmented>
      </div>
      <label className="flex items-center gap-2.5 text-caption font-semibold text-ink-2">
        People
        <select className={selectClass} value={params.get("person") ?? ""} onChange={(e) => router.push(href("person", e.target.value))}>
          <option value="">Everyone</option>
          {people.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>
      {projects.length > 1 && (
        <label className="flex items-center gap-2.5 text-caption font-semibold text-ink-2">
          Project
          <select className={selectClass} value={params.get("project") ?? ""} onChange={(e) => router.push(href("project", e.target.value))}>
            <option value="">All projects</option>
            {projects.map((p) => (
              <option key={p} value={p}>
                {p}
              </option>
            ))}
          </select>
        </label>
      )}
    </section>
  );
}
