import Link from "next/link";
import type { OrgSummary } from "@/lib/types";
import { Pill } from "./Pill";

export function OrgList({ orgs }: { orgs: OrgSummary[] }) {
  if (orgs.length === 0) {
    return <p className="text-sm text-muted">You aren&apos;t in any org yet. Create one below, or open an invite link from your admin.</p>;
  }
  return (
    <ul className="flex flex-col overflow-hidden rounded-xl border border-line bg-surface">
      {orgs.map((o) => (
        <li key={o.slug} className="border-b border-line-row last:border-b-0">
          <Link href={`/orgs/${o.slug}`} className="flex h-14 items-center justify-between px-4 text-ink no-underline hover:bg-hover hover:text-ink">
            <span className="font-semibold">{o.name}</span>
            <Pill tone={o.role === "admin" ? "dark" : "neutral"}>{o.role === "admin" ? "Admin" : "Member"}</Pill>
          </Link>
        </li>
      ))}
    </ul>
  );
}
