import Link from "next/link";
import type { OrgSummary } from "@/lib/types";

export function OrgList({ orgs }: { orgs: OrgSummary[] }) {
  if (orgs.length === 0) {
    return <p className="text-sm text-zinc-500">You aren&apos;t in any org yet. Create one, or open an invite link.</p>;
  }
  return (
    <ul className="divide-y divide-zinc-200 dark:divide-zinc-800">
      {orgs.map((o) => (
        <li key={o.slug}>
          <Link href={`/orgs/${o.slug}`} className="flex items-center justify-between py-3 hover:underline">
            <span className="font-medium">{o.name}</span>
            <span className="text-sm text-zinc-500">{o.role}</span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
