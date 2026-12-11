import Link from "next/link";
import { usd, workItemPath } from "@/lib/format";
import type { WorkItemDetail } from "@/lib/types";
import { StatusPill } from "./StatusPill";
import { Table, Td, Th } from "./Table";

export function ChildItemsTable({ slug, items }: { slug: string; items: WorkItemDetail["children"] }) {
  return (
    <Table>
      <thead>
        <tr>
          <Th>Work item</Th>
          <Th>Status</Th>
          <Th className="text-right">On this key</Th>
          <Th className="text-right">Rolled up</Th>
        </tr>
      </thead>
      <tbody>
        {items.map((c) => (
          <tr key={c.key}>
            <Td className="min-w-55 whitespace-normal">
              <div className="flex flex-col gap-0.5">
                <Link href={workItemPath(slug, c.key)} className="num text-caption font-medium no-underline hover:underline">
                  {c.key}
                </Link>
                <span>{c.title}</span>
              </div>
            </Td>
            <Td>
              <StatusPill status={c.status} />
            </Td>
            <Td className="num text-right text-ink-2">{usd(c.own_pusd)}</Td>
            <Td className="num text-right">{usd(c.rolled_pusd)}</Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
