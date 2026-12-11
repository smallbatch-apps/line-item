"use client";

import { useState } from "react";
import { categories, category } from "@/lib/categories";
import { usd } from "@/lib/format";
import type { DailyCost } from "@/lib/types";

type Day = { day: string; total: number; parts: { name: string; cost: number }[] };

const order = Object.keys(categories);
const rank = (name: string) => (order.includes(name) ? order.indexOf(name) : order.length);

// Every UTC day in the range, so quiet days show as gaps. The range defaults
// to the first and last day with spend.
function days(daily: DailyCost[], from?: string, to?: string): Day[] {
  from ??= daily[0]?.day;
  to ??= daily[daily.length - 1]?.day;
  if (!from || !to) return [];
  const byDay = new Map<string, Day>();
  for (const d of daily) {
    const day = byDay.get(d.day) ?? { day: d.day, total: 0, parts: [] };
    day.total += d.cost_pusd;
    day.parts.push({ name: d.category, cost: d.cost_pusd });
    byDay.set(d.day, day);
  }
  const out: Day[] = [];
  const end = new Date(to);
  for (let t = new Date(from); t <= end; t.setUTCDate(t.getUTCDate() + 1)) {
    const key = t.toISOString().slice(0, 10);
    const day = byDay.get(key) ?? { day: key, total: 0, parts: [] };
    day.parts.sort((a, b) => rank(a.name) - rank(b.name));
    out.push(day);
  }
  return out;
}

function label(day: string) {
  return new Date(day).toLocaleDateString("en", { day: "numeric", month: "short", timeZone: "UTC" });
}

export function DailySpendChart({ daily, from, to }: { daily: DailyCost[]; from?: string; to?: string }) {
  const [active, setActive] = useState<Day | null>(null);
  const series = days(daily, from, to);
  if (daily.length === 0) {
    return <p className="text-sm text-muted">No usage in this period.</p>;
  }
  const max = Math.max(...series.map((d) => d.total)) || 1;
  const totals = new Map<string, number>();
  for (const d of daily) totals.set(d.category, (totals.get(d.category) ?? 0) + d.cost_pusd);
  const present = [...totals.keys()].filter((c) => totals.get(c)! > 0).sort((a, b) => rank(a) - rank(b));
  const total = series.reduce((a, d) => a + d.total, 0);
  const range = series.length > 1 ? `${label(series[0].day)} – ${label(series[series.length - 1].day)}` : label(series[0].day);
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2 text-caption">
        <span className="text-ink-2">
          {active ? label(active.day) : range} · <span className="num text-ink">{usd(active ? active.total : total)}</span>
        </span>
        <span className="flex flex-wrap gap-x-3 text-muted">
          {(active?.parts ?? [])
            .filter((p) => p.cost > 0)
            .map((p) => (
              <span key={p.name}>
                {category(p.name).label} <span className="num">{usd(p.cost)}</span>
              </span>
            ))}
        </span>
      </div>
      <div className="relative mt-5 h-48 border-b border-line">
        <div className="absolute inset-x-0 top-0 border-t border-dashed border-line-row" />
        <span className="num absolute -top-5 right-0 text-xs text-faint">{usd(max)}</span>
        <div className="flex h-full items-end gap-0.5" onMouseLeave={() => setActive(null)}>
          {series.map((d) => (
            <button
              key={d.day}
              type="button"
              aria-label={`${label(d.day)}: ${usd(d.total)}`}
              onMouseEnter={() => setActive(d)}
              onFocus={() => setActive(d)}
              className={`flex h-full min-w-0 flex-1 flex-col justify-end rounded-t outline-offset-2 ${active?.day === d.day ? "bg-hover" : ""}`}
            >
              {/* Heights are the data itself, so they're set inline. */}
              <span className="mx-auto flex w-full max-w-12 flex-col-reverse gap-0.5 overflow-hidden rounded-t" style={{ height: `${(100 * d.total) / max}%` }}>
                {d.parts.map((p) => (
                  <span key={p.name} className={`w-full ${category(p.name).colour}`} style={{ flexGrow: p.cost, flexBasis: 0 }} />
                ))}
              </span>
            </button>
          ))}
        </div>
      </div>
      <div className="flex justify-between text-xs text-faint">
        <span>{label(series[0].day)}</span>
        {series.length > 1 && <span>{label(series[series.length - 1].day)}</span>}
      </div>
      <div className="flex flex-wrap gap-x-4 gap-y-2 text-caption text-ink-2">
        {present.map((c) => (
          <span key={c} className="inline-flex items-center gap-2">
            <span aria-hidden="true" className={`size-2.5 rounded-sm ${category(c).colour}`} />
            {category(c).label} <span className="num text-muted">{usd(totals.get(c)!)}</span>
          </span>
        ))}
      </div>
    </div>
  );
}
