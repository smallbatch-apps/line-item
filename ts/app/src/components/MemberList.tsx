import type { Member, Role } from "@/lib/types";
import { date } from "@/lib/format";
import { Avatar } from "./Avatar";
import { MemberRoleButton } from "./MemberRoleButton";
import { Pill } from "./Pill";
import { RemoveMemberButton } from "./RemoveMemberButton";
import { Table, Td, Th } from "./Table";

type Props = { slug: string; members: Member[]; viewerRole: Role; viewerId: string };

export function MemberList({ slug, members, viewerRole, viewerId }: Props) {
  return (
    <Table>
      <thead>
        <tr>
          <Th>Name</Th>
          <Th>Role</Th>
          <Th>Joined</Th>
          <Th>
            <span className="sr-only">Actions</span>
          </Th>
        </tr>
      </thead>
      <tbody>
        {members.map((m) => (
          <tr key={m.id}>
            <Td>
              <span className="inline-flex items-center gap-2.5">
                <Avatar name={m.name} highlight={m.id === viewerId} />
                <span className="flex flex-col">
                  <span className="font-semibold">{m.name}</span>
                  <span className="text-xs text-muted">{m.id === viewerId ? "You" : m.email}</span>
                </span>
              </span>
            </Td>
            <Td>
              <span className="inline-flex items-center gap-1.5">
                <Pill tone={m.role === "admin" ? "dark" : "neutral"}>{m.role === "admin" ? "Admin" : "Member"}</Pill>
                {m.frozen && <Pill tone="warn">No seat</Pill>}
              </span>
            </Td>
            <Td className="text-ink-2">{date(m.joined_at)}</Td>
            <Td className="text-right">
              {viewerRole === "admin" && m.id !== viewerId && (
                <span className="inline-flex gap-2">
                  <MemberRoleButton slug={slug} userId={m.id} role={m.role} />
                  <RemoveMemberButton slug={slug} userId={m.id} name={m.name} />
                </span>
              )}
            </Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
