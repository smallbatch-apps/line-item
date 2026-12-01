import type { Billing } from "@/lib/plans";

export function BillingToggle({ value, onChange }: { value: Billing; onChange: (b: Billing) => void }) {
  const tab = (on: boolean) => `h-9 cursor-pointer rounded-lg px-4 text-sm font-semibold ${on ? "bg-surface text-ink" : "text-muted hover:text-ink"}`;
  return (
    <div role="group" aria-label="Billing period" className="inline-flex gap-1 rounded-button bg-toggle p-1">
      <button type="button" aria-pressed={value === "monthly"} className={tab(value === "monthly")} onClick={() => onChange("monthly")}>
        Monthly
      </button>
      <button type="button" aria-pressed={value === "yearly"} className={tab(value === "yearly")} onClick={() => onChange("yearly")}>
        Yearly · save [X]%
      </button>
    </div>
  );
}
