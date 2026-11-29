export function initials(name: string): string {
  const parts = name.trim().split(/\s+/);
  return ((parts[0]?.[0] ?? "") + (parts.length > 1 ? parts[parts.length - 1][0] : "")).toUpperCase();
}

export function Avatar({ name, highlight = false }: { name: string; highlight?: boolean }) {
  const tone = highlight ? "bg-avatar text-accent-strong" : "bg-pill text-ink-2";
  return (
    <span aria-hidden="true" className={`inline-flex size-8 flex-none items-center justify-center rounded-full text-xs font-semibold ${tone}`}>
      {initials(name)}
    </span>
  );
}
