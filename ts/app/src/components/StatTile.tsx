import type { ReactNode } from "react";

const tones = {
  plain: { box: "border border-line bg-surface", label: "text-muted", note: "text-muted" },
  hero: { box: "bg-hero text-white", label: "text-hero-text", note: "text-hero-text" },
  warn: { box: "border border-warn-line bg-warn-tint", label: "text-warn-ink", note: "text-warn-ink" },
};

type Props = { label: string; value: string; note?: ReactNode; tone?: keyof typeof tones };

export function StatTile({ label, value, note, tone = "plain" }: Props) {
  const t = tones[tone];
  return (
    <div className={`flex min-w-0 flex-col gap-1.5 rounded-xl px-5 py-4.5 ${t.box}`}>
      <span className={`text-caption font-medium ${t.label}`}>{label}</span>
      <span className="num text-3xl font-medium">{value}</span>
      {note && <span className={`truncate text-caption ${t.note}`}>{note}</span>}
    </div>
  );
}
