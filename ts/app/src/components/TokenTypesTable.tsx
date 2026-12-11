import { count, usd } from "@/lib/format";
import type { WorkItemDetail } from "@/lib/types";
import { Table, Td, Th } from "./Table";

const labels: Record<string, string> = {
  input: "Input",
  cache_write_5m: "Cache write (5 min)",
  cache_write_1h: "Cache write (1 hour)",
  cache_read: "Cache read",
  output: "Output",
  thinking: "Thinking (part of output)",
  web_search: "Web search requests",
};

export function TokenTypesTable({ tokens }: { tokens: WorkItemDetail["tokens"] }) {
  const shown = tokens.filter((t) => t.tokens > 0);
  return (
    <Table>
      <thead>
        <tr>
          <Th>Type</Th>
          <Th className="text-right">Tokens</Th>
          <Th className="text-right">Cost</Th>
        </tr>
      </thead>
      <tbody>
        {shown.map((t) => (
          <tr key={t.name}>
            <Td className={t.name === "thinking" ? "text-ink-2 first:pl-10" : ""}>{labels[t.name] ?? t.name}</Td>
            <Td className="num text-right text-ink-2">{count(t.tokens)}</Td>
            <Td className="num text-right">{usd(t.cost_pusd)}</Td>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
