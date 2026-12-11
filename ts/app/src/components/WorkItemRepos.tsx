import { repoName, usd } from "@/lib/format";
import type { WorkItemDetail } from "@/lib/types";
import { Table, Td, Th } from "./Table";

export function WorkItemRepos({ repos, total }: { repos: WorkItemDetail["repos"]; total: number }) {
  return (
    <Table>
      <thead>
        <tr>
          <Th>Repository</Th>
          <Th className="text-right">Share</Th>
          <Th className="text-right">Cost</Th>
        </tr>
      </thead>
      <tbody>
        {repos.map((r) => (
          <tr key={r.repo}>
            <Td className="num text-caption" title={r.repo}>
              {repoName(r.repo)}
            </Td>
            <Td className="num text-right text-ink-2">{total > 0 ? `${Math.round((100 * r.cost_pusd) / total)}%` : "—"}</Td>
            <Td className="num text-right">{usd(r.cost_pusd)}</Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
