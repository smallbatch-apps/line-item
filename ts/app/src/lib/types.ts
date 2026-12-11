export type Role = "admin" | "member";

export type User = {
  id: string;
  name: string;
  email: string;
  avatar_url: string;
};

export type OrgSummary = {
  slug: string;
  name: string;
  role: Role;
};

export type Session = {
  user: User;
  orgs: OrgSummary[];
};

export type Member = User & {
  role: Role;
  joined_at: string;
  frozen: boolean;
};

export type Plan = {
  code: string;
  name: string;
  price_cents: number;
  // -1 means unlimited.
  seat_limit: number;
};

export type BillingState = {
  enabled: boolean;
  trial: boolean;
  trial_ends_at: string;
  plan: string;
  status: "none" | "active" | "past_due" | "canceled" | "ended";
  paid_until: string;
  seat_limit: number;
  seats_used: number;
  can_portal: boolean;
};

export type Billing = {
  state: BillingState;
  plans: Plan[];
  you_frozen: boolean;
};

export type ApiToken = {
  id: string;
  label: string;
  created_at: string;
  last_used_at?: string;
};

export type DailyCost = { day: string; category: string; cost_pusd: number };

export type CostItem = {
  key: string;
  title: string;
  status: string;
  parent_key: string;
  url: string;
  own_pusd: number;
  people: string[];
};

export type Costs = {
  since: string;
  until: string;
  total_pusd: number;
  unassigned_pusd: number;
  daily: DailyCost[];
  items: CostItem[];
  people: { id: string; name: string }[];
  projects: string[];
  repos: string[];
};

export type ActionResult = { error?: string; ok?: boolean; url?: string };

export type JiraStatus = {
  connected: boolean;
  available: boolean;
  site_url?: string;
  field_name?: string;
  field_ready?: boolean;
  projects?: string[];
  connected_at?: string;
  webhook_expires_at?: string;
};

export type ItemRef = { key: string; title: string; status: string };

export type WorkItemDetail = ItemRef & {
  url: string;
  ancestors: ItemRef[];
  total_pusd: number;
  calls: number;
  sessions: number;
  people: { id: string; name: string; avatar_url: string; cost_pusd: number }[];
  repos: { repo: string; cost_pusd: number }[];
  matrix: { category: string; model: string; cost_pusd: number }[];
  daily: DailyCost[];
  tokens: { name: string; tokens: number; cost_pusd: number }[];
  children: (ItemRef & { own_pusd: number; rolled_pusd: number })[];
  first_seen?: string;
  last_seen?: string;
};
