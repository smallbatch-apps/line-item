import type { ReactNode } from "react";

type Tone = "neutral" | "dark" | "accent" | "ok" | "warn";

const tones: Record<Tone, string> = {
  neutral: "bg-pill text-ink-2",
  dark: "bg-ink text-white",
  accent: "bg-accent-tint text-accent-strong",
  ok: "bg-ok-tint text-ok-ink",
  warn: "bg-warn-tint text-warn-ink",
};

export function Pill({ tone = "neutral", children }: { tone?: Tone; children: ReactNode }) {
  return <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold ${tones[tone]}`}>{children}</span>;
}
