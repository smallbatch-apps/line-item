import type { WorkItem } from "@/lib/types";
import { date, usd } from "@/lib/format";
import { StatusPill } from "./StatusPill";
import { Table, Td, Th } from "./Table";

export function WorkItemTable({ items }: { items: WorkItem[] }) {
  const assigned = items.filter((w) => w.key);
  const unassigned = items.find((w) => !w.key);
  // Titles and statuses only exist when a tracker is connected; without one,
  // work items are just the keys from branch names and assignments.
  const tracked = assigned.some((w) => w.title || w.status);
  if (items.length === 0) {
    return <p className="px-6 pb-6 text-sm text-muted">No usage recorded yet. Once someone works in a repo with line-item enabled, their costs show up here.</p>;
  }
  return (
    <Table>
      <thead>
        <tr>
          <Th>Key</Th>
          {tracked && <Th>Title</Th>}
          {tracked && <Th>Status</Th>}
          <Th>Last activity</Th>
          <Th className="text-right">Cost</Th>
        </tr>
      </thead>
      <tbody>
        {assigned.map((w) => (
          <tr key={w.key}>
            <Td>
              <WorkItemKey item={w} />
            </Td>
            {tracked && (
              <Td className="min-w-55 whitespace-normal">
                {w.title}
                {w.parent_key && <span className="text-caption text-faint"> in {w.parent_key}</span>}
              </Td>
            )}
            {tracked && (
              <Td>
                <StatusPill status={w.status} />
              </Td>
            )}
            <Td className="text-ink-2">{date(w.last_seen)}</Td>
            <Td className="num text-right">{usd(w.cost_pusd)}</Td>
          </tr>
        ))}
        {unassigned && (
          <tr className="bg-warn-tint">
            <Td className="font-semibold text-warn-ink">Unassigned</Td>
            <Td colSpan={tracked ? 3 : 1} className="whitespace-normal text-warn-ink">
              Usage on branches with no work item. Assign with <span className="num text-caption">line-item assign &lt;KEY&gt;</span>.
            </Td>
            <Td className="num text-right text-warn-ink">{usd(unassigned.cost_pusd)}</Td>
          </tr>
        )}
      </tbody>
    </Table>
  );
}

function WorkItemKey({ item }: { item: WorkItem }) {
  const key = <span className="num text-caption font-medium">{item.key}</span>;
  return item.url ? (
    <a href={item.url} target="_blank" rel="noreferrer" className="no-underline hover:underline">
      {key}
    </a>
  ) : (
    key
  );
}
