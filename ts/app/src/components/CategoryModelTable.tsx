import { category } from "@/lib/categories";
import { modelName, usd } from "@/lib/format";
import type { WorkItemDetail } from "@/lib/types";
import { Table, Td, Th } from "./Table";

function totals(cells: WorkItemDetail["matrix"], by: "category" | "model") {
  const t = new Map<string, number>();
  for (const c of cells) t.set(c[by], (t.get(c[by]) ?? 0) + c.cost_pusd);
  return [...t.entries()].filter(([, v]) => v > 0).sort((a, b) => b[1] - a[1]);
}

export function CategoryModelTable({ matrix, total }: { matrix: WorkItemDetail["matrix"]; total: number }) {
  const rows = totals(matrix, "category");
  const cols = totals(matrix, "model");
  const cell = (cat: string, model: string) => matrix.find((c) => c.category === cat && c.model === model)?.cost_pusd ?? 0;
  if (rows.length === 0) {
    return <p className="px-6 pb-6 text-sm text-muted">Nothing priced yet.</p>;
  }
  return (
    <Table>
      <thead>
        <tr>
          <Th>Category</Th>
          {cols.map(([m]) => (
            <Th key={m} className="text-right">
              {modelName(m)}
            </Th>
          ))}
          <Th className="text-right">Total</Th>
        </tr>
      </thead>
      <tbody>
        {rows.map(([cat, catTotal]) => (
          <tr key={cat}>
            <Td>
              <span className="inline-flex items-center gap-2.5">
                <span aria-hidden="true" className={`size-2.5 flex-none rounded-sm ${category(cat).colour}`} />
                {category(cat).label}
              </span>
            </Td>
            {cols.map(([m]) => {
              const v = cell(cat, m);
              return (
                <Td key={m} className="num text-right">
                  {v > 0 ? usd(v) : <span className="text-faint">—</span>}
                </Td>
              );
            })}
            <Td className="num text-right font-semibold">{usd(catTotal)}</Td>
          </tr>
        ))}
        <tr className="bg-surface-muted">
          <Td className="font-semibold">Total</Td>
          {cols.map(([m, v]) => (
            <Td key={m} className="num text-right font-semibold">
              {usd(v)}
            </Td>
          ))}
          <Td className="num text-right font-bold">{usd(total)}</Td>
        </tr>
      </tbody>
    </Table>
  );
}
