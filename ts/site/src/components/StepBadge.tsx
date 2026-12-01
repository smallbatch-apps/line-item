export function StepBadge({ n, small = false }: { n: number; small?: boolean }) {
  return (
    <span className={`num flex flex-none items-center justify-center rounded-lg bg-accent-tint font-medium text-accent-strong ${small ? "size-7 text-fine" : "size-8"}`}>
      {n}
    </span>
  );
}
