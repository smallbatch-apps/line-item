import { usd } from "@/lib/format";
import type { WorkItemDetail } from "@/lib/types";
import { Avatar } from "./Avatar";
import { Table, Td, Th } from "./Table";

export function WorkItemPeople({ people, total }: { people: WorkItemDetail["people"]; total: number }) {
  return (
    <Table>
      <thead>
        <tr>
          <Th>Person</Th>
          <Th className="text-right">Share</Th>
          <Th className="text-right">Cost</Th>
        </tr>
      </thead>
      <tbody>
        {people.map((p) => (
          <tr key={p.id}>
            <Td>
              <span className="inline-flex items-center gap-2.5">
                <Avatar name={p.name} />
                {p.name}
              </span>
            </Td>
            <Td className="num text-right text-ink-2">{total > 0 ? `${Math.round((100 * p.cost_pusd) / total)}%` : "—"}</Td>
            <Td className="num text-right">{usd(p.cost_pusd)}</Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
