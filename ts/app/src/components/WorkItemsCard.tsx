"use client";

import { useState } from "react";
import { tree } from "@/lib/rollup";
import type { CostItem, Costs } from "@/lib/types";
import { Segmented, segmentClass } from "./Segmented";
import { Table, Th } from "./Table";
import { WorkItemRow } from "./WorkItemRow";

type Mode = "rolled" | "key";

const hints: Record<Mode, string> = {
  key: "Each work item on its own, only usage logged directly on it.",
  rolled: "Everything rolled into its top-level item. Expand to drill down.",
};

export function WorkItemsCard({ slug, costs }: { slug: string; costs: Costs }) {
  const t = tree(costs.items);
  const [mode, setMode] = useState<Mode>("rolled");
  const [open, setOpen] = useState<Set<string>>(new Set());
  const rolled = t.hasHierarchy && mode === "rolled";
  const names = new Map(costs.people.map((p) => [p.id, p.name]));
  const parents = new Map(costs.items.map((i) => [i.key, i.parent_key]));
  const toggle = (key: string) => setOpen((o) => new Set(o.has(key) ? [...o].filter((k) => k !== key) : [...o, key]));

  const rows: { item: CostItem; depth: number }[] = [];
  const emit = (item: CostItem, depth: number) => {
    rows.push({ item, depth });
    if (open.has(item.key)) t.children(item.key).forEach((c) => emit(c, depth + 1));
  };
  if (rolled) t.roots.forEach((r) => emit(r, 0));
  else costs.items.filter((i) => i.own_pusd > 0).sort((a, b) => b.own_pusd - a.own_pusd).forEach((i) => rows.push({ item: i, depth: 0 }));

  return (
    <section className="flex flex-col rounded-xl border border-line bg-surface">
      <div className="flex flex-wrap items-center justify-between gap-3 px-6 py-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-section font-semibold">Work items</h2>
          {t.hasHierarchy && <span className="text-caption text-muted">{hints[mode]}</span>}
        </div>
        {t.hasHierarchy && (
          <div className="flex items-center gap-2.5">
            <span className="text-caption font-semibold text-ink-2">Roll up</span>
            <Segmented label="Roll up">
              <button type="button" aria-pressed={mode === "key"} onClick={() => setMode("key")} className={segmentClass(mode === "key")}>
                Key
              </button>
              <button type="button" aria-pressed={mode === "rolled"} onClick={() => setMode("rolled")} className={segmentClass(mode === "rolled")}>
                Rolled up
              </button>
            </Segmented>
          </div>
        )}
      </div>
      {rows.length === 0 ? (
        <p className="px-6 pb-6 text-sm text-muted">No work items with cost in this period.</p>
      ) : (
        <Table>
          <thead>
            <tr>
              <Th>Work item</Th>
              <Th>People</Th>
              <Th className="text-right">{rolled ? "On this key" : "Cost"}</Th>
              {rolled && <Th className="text-right">Rolled up</Th>}
            </tr>
          </thead>
          <tbody>
            {rows.map(({ item, depth }) => (
              <WorkItemRow
                key={item.key}
                slug={slug}
                item={item}
                depth={depth}
                rolled={rolled}
                rolledPUSD={t.rolled(item.key)}
                people={(rolled ? t.people(item.key) : item.people).map((id) => names.get(id) ?? "Unknown")}
                parentKey={rolled ? undefined : parents.get(item.key)}
                expandable={rolled && t.children(item.key).length > 0}
                open={open.has(item.key)}
                onToggle={() => toggle(item.key)}
              />
            ))}
          </tbody>
        </Table>
      )}
      {rolled && rows.length > 0 && (
        <p className="border-t border-line-row px-6 py-3.5 text-caption text-muted">
          &ldquo;On this key&rdquo; is usage logged on that work item itself. &ldquo;Rolled up&rdquo; adds everything beneath it, so a top-level item shows the whole feature.
        </p>
      )}
    </section>
  );
}
