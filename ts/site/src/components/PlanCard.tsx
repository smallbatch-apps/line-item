import type { Billing, plans } from "@/lib/plans";
import { priceUnit } from "@/lib/plans";

type Plan = (typeof plans)[number];

export function PlanCard({ plan, billing, selected, onSelect }: { plan: Plan; billing: Billing; selected: boolean; onSelect: () => void }) {
  const cta = plan.id === "enterprise" ? (selected ? "Selected · we’ll be in touch" : "Contact sales") : selected ? "Selected" : `Choose ${plan.name}`;
  return (
    <div className={`flex flex-col gap-4.5 rounded-2xl bg-surface p-7 ${selected ? "border-2 border-accent" : "border border-line"}`}>
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-xl font-bold">{plan.name}</h2>
        {plan.popular && <span className="rounded-full bg-accent-tint px-2.5 py-0.5 text-xs font-semibold text-accent-strong">Most teams</span>}
      </div>
      <p className="min-h-11.5 text-body leading-normal text-muted">{plan.blurb}</p>
      <div className="flex items-baseline gap-1.5">
        <span className="num text-stat font-medium">{plan.price}</span>
        <span className="text-sm text-muted">{priceUnit(plan.id, billing)}</span>
      </div>
      <ul className="flex flex-1 flex-col gap-2.5 text-sm text-ink-2">
        {plan.items.map((it) => (
          <li key={it} className="flex items-start gap-2.5">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" className="mt-0.5 flex-none stroke-ok-ink">
              <path d="M5 12l5 5 9-10" />
            </svg>
            {it}
          </li>
        ))}
      </ul>
      <button
        type="button"
        aria-pressed={selected}
        onClick={onSelect}
        className={`h-11 cursor-pointer rounded-button text-body font-semibold ${selected ? "bg-accent text-white" : "border border-line-input bg-surface text-ink hover:bg-page"}`}
      >
        {cta}
      </button>
    </div>
  );
}
