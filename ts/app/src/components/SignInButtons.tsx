import { buttonClasses } from "./Button";
import { Icon } from "./Icon";

const providers: Record<string, { label: string; icon: string; variant: "dark" | "secondary" }> = {
  github: { label: "Continue with GitHub", icon: "github", variant: "dark" },
  google: { label: "Continue with Google", icon: "google", variant: "secondary" },
};

export function SignInButtons({ available, next }: { available: string[]; next: string }) {
  if (available.length === 0) {
    return <p className="text-sm text-muted">No sign-in providers are configured on the server.</p>;
  }
  return (
    <div className="flex flex-col gap-3">
      {available.map((p) => {
        const { label, icon, variant } = providers[p] ?? { label: p, icon: "", variant: "secondary" as const };
        return (
          <a key={p} href={`/api/auth/${p}/start?next=${encodeURIComponent(next)}`} className={`${buttonClasses(variant)} h-12 rounded-xl text-base ${variant === "dark" ? "hover:text-white" : "hover:text-ink"}`}>
            {icon && <Icon family="fa-brands" name={icon} className="text-lg" />}
            {label}
          </a>
        );
      })}
    </div>
  );
}
