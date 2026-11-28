import type { Member, Role } from "@/lib/types";
import { date } from "@/lib/format";
import { RemoveMemberButton } from "./RemoveMemberButton";

type Props = { slug: string; members: Member[]; viewerRole: Role; viewerId: string };

export function MemberList({ slug, members, viewerRole, viewerId }: Props) {
  return (
    <ul className="divide-y divide-zinc-200 dark:divide-zinc-800">
      {members.map((m) => (
        <li key={m.id} className="flex items-center justify-between gap-4 py-3">
          <div>
            <p className="font-medium">{m.name}</p>
            <p className="text-sm text-zinc-500">
              {m.role} · joined {date(m.joined_at)}
            </p>
          </div>
          {viewerRole === "admin" && m.id !== viewerId && <RemoveMemberButton slug={slug} userId={m.id} name={m.name} />}
        </li>
      ))}
    </ul>
  );
}
