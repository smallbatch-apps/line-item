export type PlanId = "starter" | "team" | "enterprise";
export type Billing = "monthly" | "yearly";

// Names, tiers and prices are placeholders until the business model is set
// (see docs/design-site/SITE.md); brackets mark what's undecided.
export const plans: { id: PlanId; name: string; blurb: string; price: string; popular?: boolean; items: string[] }[] = [
  {
    id: "starter",
    name: "Starter",
    blurb: "For a small team trying LineItem on one project.",
    price: "[PRICE]",
    items: ["Up to [N] developers", "Cost on every ticket in Jira", "Team dashboard", "Unassigned spend"],
  },
  {
    id: "team",
    name: "Team",
    popular: true,
    blurb: "For teams that want to plan and reduce AI spend.",
    price: "[PRICE]",
    items: ["Everything in Starter", "Unlimited developers", "Optimization opportunities", "Spend by epic and period", "Several orgs per account"],
  },
  {
    id: "enterprise",
    name: "Enterprise",
    blurb: "For larger organizations with security and billing needs.",
    price: "Custom",
    items: ["Everything in Team", "SSO and audit log [confirm]", "Self-hosting [later]", "Invoice billing"],
  },
];

export function priceUnit(id: PlanId, billing: Billing) {
  if (id === "enterprise") return "talk to us";
  return billing === "yearly" ? "per developer / month, billed yearly" : "per developer / month";
}
