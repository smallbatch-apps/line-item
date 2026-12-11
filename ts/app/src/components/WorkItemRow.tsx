import Link from "next/link";
import { usd, workItemPath } from "@/lib/format";
import type { CostItem } from "@/lib/types";
import { initials } from "./Avatar";
import { Td } from "./Table";

const indents = ["", "pl-7", "pl-14", "pl-21", "pl-28"];

type Props = {
  slug: string;
  item: CostItem;
  depth: number;
  rolled: boolean;
  rolledPUSD: number;
  people: string[];
  parentKey?: string;
  expandable: boolean;
  open: boolean;
  onToggle: () => void;
};

export function WorkItemRow({ slug, item, depth, rolled, rolledPUSD, people, parentKey, expandable, open, onToggle }: Props) {
  return (
    <tr className={depth > 0 ? "bg-surface-muted" : ""}>
      <Td className="min-w-75 whitespace-normal">
        <div className={`flex items-center gap-2.5 ${indents[Math.min(depth, indents.length - 1)]}`}>
          {rolled &&
            (expandable ? (
              <button
                type="button"
                onClick={onToggle}
                aria-expanded={open}
                aria-label={`${open ? "Collapse" : "Expand"} ${item.key}`}
                className="size-7 flex-none cursor-pointer rounded-md border border-line-input bg-surface text-sm font-semibold text-ink-2"
              >
                {open ? "−" : "+"}
              </button>
            ) : (
              <span aria-hidden="true" className="w-7 flex-none" />
            ))}
          <div className="flex min-w-0 flex-col gap-0.5">
            <Link href={workItemPath(slug, item.key)} className="num text-caption font-medium no-underline hover:underline">
              {item.key}
            </Link>
            {(item.title || parentKey) && (
              <span className={depth === 0 && rolled ? "font-semibold" : "text-ink-2"}>
                {item.title}
                {parentKey && <span className="text-caption text-faint"> in {parentKey}</span>}
              </span>
            )}
          </div>
        </div>
      </Td>
      <Td className="text-caption text-ink-2">
        <span title={people.join(", ")}>{people.length ? people.map(initials).join(", ") : "—"}</span>
      </Td>
      <Td className={`num text-right ${rolled ? "text-muted" : ""}`}>{item.own_pusd > 0 ? usd(item.own_pusd) : "—"}</Td>
      {rolled && <Td className="num text-right font-semibold">{usd(rolledPUSD)}</Td>}
    </tr>
  );
}
