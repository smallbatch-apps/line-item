import { Pill } from "./Pill";

// Trackers let teams name statuses freely, so the colour comes from what the
// name usually means: finished, under review, in progress, or not started.
function tone(status: string) {
  const s = status.toLowerCase();
  if (/done|closed|resolved|complete|shipped/.test(s)) return "ok";
  if (/review|qa|test|verif/.test(s)) return "warn";
  if (/progress|doing|develop|active/.test(s)) return "accent";
  return "neutral";
}

export function StatusPill({ status }: { status: string }) {
  return status ? <Pill tone={tone(status)}>{status}</Pill> : null;
}
