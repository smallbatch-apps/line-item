import type { CostItem } from "./types";

export type Tree = {
  roots: CostItem[];
  children: (key: string) => CostItem[];
  rolled: (key: string) => number;
  people: (key: string) => string[];
  hasHierarchy: boolean;
};

// tree arranges work items under their parents. The server sends every
// parent of an item with cost, so each chain reaches a root.
export function tree(items: CostItem[]): Tree {
  const byKey = new Map(items.map((i) => [i.key, i]));
  const kids = new Map<string, CostItem[]>();
  const roots: CostItem[] = [];
  for (const i of items) {
    if (i.parent_key && byKey.has(i.parent_key)) {
      kids.set(i.parent_key, [...(kids.get(i.parent_key) ?? []), i]);
    } else {
      roots.push(i);
    }
  }
  const rolledMemo = new Map<string, number>();
  const rolled = (key: string): number => {
    if (!rolledMemo.has(key)) {
      const own = byKey.get(key)?.own_pusd ?? 0;
      rolledMemo.set(key, own + (kids.get(key) ?? []).reduce((a, c) => a + rolled(c.key), 0));
    }
    return rolledMemo.get(key)!;
  };
  const people = (key: string): string[] => [...new Set([...(byKey.get(key)?.people ?? []), ...(kids.get(key) ?? []).flatMap((c) => people(c.key))])];
  const byRolled = (a: CostItem, b: CostItem) => rolled(b.key) - rolled(a.key);
  return {
    roots: roots.filter((r) => rolled(r.key) > 0).sort(byRolled),
    children: (key) => (kids.get(key) ?? []).filter((c) => rolled(c.key) > 0).sort(byRolled),
    rolled,
    people,
    hasHierarchy: kids.size > 0,
  };
}

// A key's project is its prefix: "PROJ" in "PROJ-12".
export function project(key: string): string | undefined {
  return /^([A-Za-z][A-Za-z0-9_]*)-\d+$/.exec(key)?.[1];
}
