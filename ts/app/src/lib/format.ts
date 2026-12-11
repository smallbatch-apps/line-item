// Costs arrive as integer pico-USD.
export function usd(pusd: number): string {
  const d = pusd / 1e12;
  return d >= 1 || d === 0 ? `$${d.toFixed(2)}` : `$${d.toFixed(4)}`;
}

export function dollars(cents: number): string {
  return `$${(cents / 100).toFixed(2)}`;
}

export function date(iso: string): string {
  return new Date(iso).toLocaleDateString("en", { day: "numeric", month: "short", year: "numeric" });
}

export function count(n: number): string {
  return n.toLocaleString("en");
}

// "claude-opus-5-5" reads as "Opus 5.5"; ids we don't recognise show as sent.
export function modelName(id: string): string {
  const m = /^claude-([a-z]+)-(\d+)-(\d+)/.exec(id);
  return m ? `${m[1][0].toUpperCase()}${m[1].slice(1)} ${m[2]}.${m[3]}` : id;
}

export function workItemPath(slug: string, key: string): string {
  return `/orgs/${slug}/work/${encodeURIComponent(key)}`;
}

// "github.com/acme/api" reads as "acme/api"; a repo without a remote is
// stored as its folder name and shows as is.
export function repoName(repo: string): string {
  if (!repo) return "No repository";
  const parts = repo.split("/");
  return parts.length > 2 && parts[0].includes(".") ? parts.slice(1).join("/") : repo;
}
