import type { Billing, BillingState, Plan, Role } from "@/lib/types";
import { date, dollars } from "@/lib/format";
import { ChoosePlanButton } from "./ChoosePlanButton";
import { ManageBillingButton } from "./ManageBillingButton";
import { Pill } from "./Pill";

type Props = { slug: string; billing: Billing; role: Role };

export function BillingCard({ slug, billing, role }: Props) {
  const { state, plans } = billing;
  const paying = !state.trial && state.seat_limit !== 0;
  return (
    <div className="flex flex-col gap-4">
      <p className="text-caption text-ink-2">
        <Summary state={state} />
      </p>
      <ul className="flex flex-col gap-2">
        {plans.map((p) => (
          <PlanRow key={p.code} slug={slug} plan={p} current={paying && state.plan === p.code} paying={paying} admin={role === "admin"} />
        ))}
      </ul>
      {role === "admin" && state.can_portal && (
        <div>
          <ManageBillingButton slug={slug} />
        </div>
      )}
    </div>
  );
}

function Summary({ state }: { state: BillingState }) {
  const seats = `${state.seats_used} ${state.seats_used === 1 ? "seat" : "seats"} in use`;
  if (state.trial) {
    return `Free trial until ${date(state.trial_ends_at)}, with no seat limit. ${seats}.`;
  }
  if (state.seat_limit === 0) {
    return `The trial has ended, so uploads are paused and waiting on each person's machine. Choose a plan to pick up where you left off. ${seats}.`;
  }
  const limit = state.seat_limit === -1 ? "" : ` of ${state.seat_limit}`;
  switch (state.status) {
    case "past_due":
      return `The last payment failed. Update your card to keep your plan. ${state.seats_used}${limit} seats in use.`;
    case "canceled":
      return `Cancelled. Your plan runs until ${date(state.paid_until)}. ${state.seats_used}${limit} seats in use.`;
    default:
      return `Renews ${date(state.paid_until)}. ${state.seats_used}${limit} seats in use.`;
  }
}

type RowProps = { slug: string; plan: Plan; current: boolean; paying: boolean; admin: boolean };

function PlanRow({ slug, plan, current, paying, admin }: RowProps) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-line px-5 py-4">
      <div className="flex flex-col gap-1">
        <span className="flex items-center gap-2.5 font-semibold">
          {plan.name}
          {current && <Pill tone="ok">Current plan</Pill>}
        </span>
        <span className="text-caption text-muted">
          <span className="num">{dollars(plan.price_cents)}</span> a month, flat
        </span>
      </div>
      {admin && !current && <ChoosePlanButton slug={slug} plan={plan.code} label={paying ? "Switch" : "Subscribe"} />}
    </li>
  );
}
