import { buttonClasses } from "./Button";

const providers: Record<string, { label: string; variant: "dark" | "secondary" }> = {
  github: { label: "Continue with GitHub", variant: "dark" },
  google: { label: "Continue with Google", variant: "secondary" },
};

export function SignInButtons({ available, next }: { available: string[]; next: string }) {
  if (available.length === 0) {
    return <p className="text-sm text-muted">No sign-in providers are configured on the server.</p>;
  }
  return (
    <div className="flex flex-col gap-3">
      {available.map((p) => {
        const { label, variant } = providers[p] ?? { label: p, variant: "secondary" as const };
        return (
          <a key={p} href={`/api/auth/${p}/start?next=${encodeURIComponent(next)}`} className={`${buttonClasses(variant)} h-12 rounded-xl text-base ${variant === "dark" ? "hover:text-white" : "hover:text-ink"}`}>
            {label}
          </a>
        );
      })}
    </div>
  );
}
