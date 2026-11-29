import type { Member, Role } from "@/lib/types";
import { date } from "@/lib/format";
import { Avatar } from "./Avatar";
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
              <Pill tone={m.role === "admin" ? "dark" : "neutral"}>{m.role === "admin" ? "Admin" : "Member"}</Pill>
            </Td>
            <Td className="text-ink-2">{date(m.joined_at)}</Td>
            <Td className="text-right">{viewerRole === "admin" && m.id !== viewerId && <RemoveMemberButton slug={slug} userId={m.id} name={m.name} />}</Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
