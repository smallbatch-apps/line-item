import Link from "next/link";
import { usd, workItemPath } from "@/lib/format";
import { project } from "@/lib/rollup";
import type { Costs } from "@/lib/types";
import { StatTile } from "./StatTile";

export function CostTiles({ slug, costs }: { slug: string; costs: Costs }) {
  const withCost = costs.items.filter((i) => i.own_pusd > 0);
  const projects = new Set(withCost.map((i) => project(i.key)).filter(Boolean));
  const biggest = withCost.reduce<(typeof withCost)[number] | undefined>((a, i) => (!a || i.own_pusd > a.own_pusd ? i : a), undefined);
  return (
    <section aria-label="Summary" className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <StatTile label="Total spend" value={usd(costs.total_pusd)} note="Including unassigned" />
      <StatTile
        label="Work items with cost"
        value={String(withCost.length)}
        note={projects.size > 0 ? `across ${projects.size} ${projects.size === 1 ? "project" : "projects"}` : undefined}
      />
      <StatTile
        label="Biggest work item"
        value={usd(biggest?.own_pusd ?? 0)}
        note={
          biggest && (
            <Link href={workItemPath(slug, biggest.key)} className="text-muted">
              <span className="num">{biggest.key}</span> {biggest.title}
            </Link>
          )
        }
      />
      <StatTile tone="warn" label="Unassigned" value={usd(costs.unassigned_pusd)} note="No work item on the branch" />
    </section>
  );
}
