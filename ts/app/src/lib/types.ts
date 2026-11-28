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
};

export type ApiToken = {
  id: string;
  label: string;
  created_at: string;
  last_used_at?: string;
};

export type WorkItem = {
  key: string;
  calls: number;
  cost_pusd: number;
  last_seen: string;
};

export type ActionResult = { error?: string; ok?: boolean; url?: string };
