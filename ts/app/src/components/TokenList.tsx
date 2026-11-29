import type { ApiToken } from "@/lib/types";
import { date } from "@/lib/format";
import { RevokeTokenButton } from "./RevokeTokenButton";
import { Table, Td, Th } from "./Table";

export function TokenList({ slug, tokens }: { slug: string; tokens: ApiToken[] }) {
  if (tokens.length === 0) {
    return (
      <p className="px-6 pb-6 text-sm text-muted">
        No tokens yet. Run <span className="num text-caption">line-item login</span> in a terminal to get one.
      </p>
    );
  }
  return (
    <Table>
      <thead>
        <tr>
          <Th>Machine</Th>
          <Th>Created</Th>
          <Th>Last used</Th>
          <Th>
            <span className="sr-only">Actions</span>
          </Th>
        </tr>
      </thead>
      <tbody>
        {tokens.map((t) => (
          <tr key={t.id}>
            <Td className="font-semibold">{t.label.replace(/^CLI on /, "") || "CLI token"}</Td>
            <Td className="text-ink-2">{date(t.created_at)}</Td>
            <Td className="text-ink-2">{t.last_used_at ? date(t.last_used_at) : "Not yet"}</Td>
            <Td className="text-right">
              <RevokeTokenButton slug={slug} id={t.id} />
            </Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
