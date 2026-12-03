import Link from "next/link";
import type { Billing, Role } from "@/lib/types";

type Props = { slug: string; billing: Billing; role: Role };

export function BillingNotice({ slug, billing, role }: Props) {
  const message = notice(billing, role);
  if (!message) {
    return null;
  }
  return (
    <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-warn-line bg-warn-tint px-5 py-3.5 text-caption text-warn-ink">
      <span>{message}</span>
      {role === "admin" && (
        <Link href={`/orgs/${slug}/settings`} className="font-semibold text-warn-ink">
          Billing settings
        </Link>
      )}
    </div>
  );
}

function notice({ state, you_frozen }: Billing, role: Role): string | null {
  if (!state.enabled) {
    return null;
  }
  if (role === "admin") {
    if (!state.trial && state.seat_limit === 0) {
      return "The trial has ended, so nobody's usage is uploading. It's kept on each person's machine and arrives once you choose a plan.";
    }
    if (state.seat_limit !== -1 && state.seats_used > state.seat_limit) {
      const over = state.seats_used - state.seat_limit;
      return `Out of seats: ${over} ${over === 1 ? "member's" : "members'"} usage is waiting on their machines. Upgrade, or remove members you don't need.`;
    }
    return null;
  }
  return you_frozen ? "This org is out of seats, so your usage is waiting on your machine. It uploads once an admin frees a seat or upgrades." : null;
}
