import Link from "next/link";
import type { OrgSummary } from "@/lib/types";
import { ChevronIcon } from "./NavIcons";

// A native disclosure, so switching orgs needs no client JavaScript.
export function OrgSwitcher({ current, orgs }: { current: OrgSummary; orgs: OrgSummary[] }) {
  return (
    <details className="group relative mb-4">
      <summary className="flex h-11 cursor-pointer list-none items-center justify-between rounded-lg border border-line-input bg-surface px-3 text-sm font-semibold">
        {current.name}
        <ChevronIcon />
      </summary>
      <div className="absolute inset-x-0 top-12 z-10 flex flex-col rounded-lg border border-line bg-surface p-1 shadow-sm">
        {orgs.map((o) => (
          <Link key={o.slug} href={`/orgs/${o.slug}`} className="rounded-md px-3 py-2 text-sm text-ink no-underline hover:bg-hover hover:text-ink">
            {o.name}
          </Link>
        ))}
        <Link href="/orgs" className="rounded-md px-3 py-2 text-caption text-muted no-underline hover:bg-hover">
          All orgs · create one
        </Link>
      </div>
    </details>
  );
}
