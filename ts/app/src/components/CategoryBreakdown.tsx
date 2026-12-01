import { category } from "@/lib/categories";
import { usd } from "@/lib/format";

type Line = { name: string; cost_pusd: number };

function pct(part: number, total: number) {
  return total > 0 ? Math.round((100 * part) / total) : 0;
}

// Shares that round to zero still cost something, so they read "<1%".
function share(part: number, total: number) {
  const p = pct(part, total);
  return p === 0 && part > 0 ? "<1%" : `${p}%`;
}

export function CategoryBreakdown({ lines, total }: { lines: Line[]; total: number }) {
  const shown = lines.filter((l) => l.cost_pusd > 0);
  if (total === 0 || shown.length === 0) {
    return <p className="text-sm text-muted">Nothing priced yet.</p>;
  }
  const summary = shown.map((l) => `${category(l.name).label} ${share(l.cost_pusd, total)}`).join(", ");
  return (
    <div className="flex flex-col gap-4.5">
      <div role="img" aria-label={summary} className="flex h-3.5 gap-0.5 overflow-hidden rounded-full">
        {shown.map((l) => (
          // Segment widths are the data itself, so they're set inline.
          <div key={l.name} className={`basis-0 ${category(l.name).colour}`} style={{ flexGrow: l.cost_pusd }} />
        ))}
      </div>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
        {shown.map((l) => (
          <div key={l.name} className="flex items-start gap-2.5">
            <span aria-hidden="true" className={`mt-1 size-2.5 flex-none rounded-sm ${category(l.name).colour}`} />
            <div className="flex flex-col gap-0.5">
              <span className="text-caption text-ink-2">{category(l.name).label}</span>
              <span className="num">
                {usd(l.cost_pusd)} <span className="text-caption text-faint">{share(l.cost_pusd, total)}</span>
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
