export function FeatureCard({ kicker, kickerClass, title, items }: { kicker: string; kickerClass: string; title: string; items: string[] }) {
  return (
    <div className="flex min-w-0 grow basis-105 flex-col gap-3.5 rounded-panel border border-line bg-surface-muted p-7">
      <span className={`text-fine font-semibold ${kickerClass}`}>{kicker}</span>
      <h3 className="text-card font-bold">{title}</h3>
      <ul className="list-disc pl-5 text-body leading-loose text-ink-2">
        {items.map((it) => (
          <li key={it}>{it}</li>
        ))}
      </ul>
    </div>
  );
}
