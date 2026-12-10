import { signUp } from "@/lib/links";
import type { PlanId } from "@/lib/plans";
import { Icon } from "./Icon";

export function AccountPanel({ plan, planName }: { plan: PlanId; planName: string }) {
  const href = signUp(plan);
  return (
    <div className="flex min-w-0 grow basis-105 flex-col gap-5 rounded-2xl bg-ink p-9 text-page">
      <div className="flex flex-col gap-2">
        <span className="text-fine font-semibold text-accent-on-dark">{planName} · 14-day free trial</span>
        <h2 className="text-subhead font-bold tracking-tight">Create your account</h2>
        <p className="text-body leading-relaxed text-on-dark">Sign up with the account your team already uses. LineItem never stores a password.</p>
      </div>
      <div className="flex flex-col gap-3">
        <a href={href} className="flex h-12 items-center justify-center gap-2.5 rounded-button bg-white text-body font-semibold text-ink no-underline hover:bg-accent-tint hover:text-ink">
          <Icon family="fa-brands" name="github" className="text-lg" />
          Sign up with GitHub
        </a>
        <a href={href} className="flex h-12 items-center justify-center gap-2.5 rounded-button border border-ink-line text-body font-semibold text-white no-underline hover:bg-ink-panel hover:text-white">
          <Icon family="fa-brands" name="google" className="text-lg" />
          Sign up with Google
        </a>
      </div>
      <p className="text-fine leading-relaxed text-fine-print">
        No card needed for the trial. By signing up you agree to the{" "}
        <a href="/terms" className="text-fine-print underline hover:text-white">
          Terms
        </a>{" "}
        and{" "}
        <a href="/privacy" className="text-fine-print underline hover:text-white">
          Privacy policy
        </a>
        . Joining a teammate&apos;s org? Use the invite link they sent instead.
      </p>
    </div>
  );
}
