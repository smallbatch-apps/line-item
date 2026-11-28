import type { WorkItem } from "@/lib/types";
import { date, usd } from "@/lib/format";

export function WorkItemTable({ items }: { items: WorkItem[] }) {
  if (items.length === 0) {
    return <p className="text-sm text-zinc-500">No usage recorded yet.</p>;
  }
  return (
    <table className="w-full text-sm">
      <thead className="text-left text-zinc-500">
        <tr>
          <th className="py-2 font-medium">Work item</th>
          <th className="py-2 text-right font-medium">Model calls</th>
          <th className="py-2 text-right font-medium">Cost</th>
          <th className="py-2 text-right font-medium">Last activity</th>
        </tr>
      </thead>
      <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
        {items.map((w) => (
          <tr key={w.key || "unassigned"}>
            <td className="py-2 font-mono">{w.key || <span className="font-sans italic text-zinc-500">Unassigned</span>}</td>
            <td className="py-2 text-right tabular-nums">{w.calls}</td>
            <td className="py-2 text-right tabular-nums">{usd(w.cost_pusd)}</td>
            <td className="py-2 text-right text-zinc-500">{date(w.last_seen)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
