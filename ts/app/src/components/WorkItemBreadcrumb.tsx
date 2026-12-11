import Link from "next/link";
import { workItemPath } from "@/lib/format";
import type { ItemRef } from "@/lib/types";

export function WorkItemBreadcrumb({ slug, ancestors, current }: { slug: string; ancestors: ItemRef[]; current: string }) {
  return (
    <nav aria-label="Breadcrumb" className="flex flex-wrap gap-2 text-caption text-muted">
      <Link href={`/orgs/${slug}`}>Costs</Link>
      {ancestors.map((a) => (
        <span key={a.key} className="flex gap-2">
          <span aria-hidden="true">/</span>
          <Link href={workItemPath(slug, a.key)}>
            <span className="num">{a.key}</span> {a.title}
          </Link>
        </span>
      ))}
      <span aria-hidden="true">/</span>
      <span className="num text-ink">{current}</span>
    </nav>
  );
}
