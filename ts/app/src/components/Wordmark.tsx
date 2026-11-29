export function Wordmark({ onDark = false }: { onDark?: boolean }) {
  return (
    <span className="inline-flex items-center gap-2 text-section font-bold tracking-tight">
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" strokeWidth="2" strokeLinecap="round" aria-hidden="true" className={onDark ? "stroke-hero-accent" : "stroke-accent"}>
        <path d="M4 6h16M4 12h10M4 18h6" />
        <path d="M17 15l3 3-3 3" />
      </svg>
      line-item
    </span>
  );
}
