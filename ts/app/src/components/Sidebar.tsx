import type { OrgSummary, User } from "@/lib/types";
import { Avatar } from "./Avatar";
import { NavLink } from "./NavLink";
import { CostsIcon, MembersIcon, SettingsIcon } from "./NavIcons";
import { OrgSwitcher } from "./OrgSwitcher";
import { SignOutButton } from "./SignOutButton";
import { Wordmark } from "./Wordmark";

type Props = { org: OrgSummary; orgs: OrgSummary[]; user: User };

export function Sidebar({ org, orgs, user }: Props) {
  const base = `/orgs/${org.slug}`;
  return (
    <nav aria-label="Main" className="flex max-w-full grow basis-55 flex-col gap-1 border-r border-line bg-surface-muted px-4 py-6">
      <div className="px-3 pb-5">
        <Wordmark />
      </div>
      <OrgSwitcher current={org} orgs={orgs} />
      <NavLink href={base} icon={<CostsIcon />}>
        Costs
      </NavLink>
      <NavLink href={`${base}/members`} icon={<MembersIcon />}>
        Members
      </NavLink>
      <NavLink href={`${base}/settings`} icon={<SettingsIcon />}>
        Settings
      </NavLink>
      <div className="mt-auto flex items-center gap-2.5 border-t border-line px-3 pt-4 text-sm">
        <Avatar name={user.name} highlight />
        <div className="flex min-w-0 flex-1 flex-col">
          <span className="truncate font-semibold">{user.name}</span>
          <span className="text-xs text-muted">{org.role === "admin" ? "Admin" : "Member"}</span>
        </div>
        <SignOutButton />
      </div>
    </nav>
  );
}
