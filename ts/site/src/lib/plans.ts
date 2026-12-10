export type PlanId = "small" | "unlimited";

const features = ["Cost on every ticket in Jira", "Team dashboard", "Unassigned spend"];

export const plans: { id: PlanId; name: string; blurb: string; price: string; items: string[] }[] = [
  {
    id: "small",
    name: "Up to 10 seats",
    blurb: "For a small team, or one trying LineItem out.",
    price: "$14.95",
    items: ["Up to 10 people in your org", ...features],
  },
  {
    id: "unlimited",
    name: "Unlimited seats",
    blurb: "For teams of any size.",
    price: "$49.95",
    items: ["As many people as you like", ...features],
  },
];
