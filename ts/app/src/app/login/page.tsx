import { redirect } from "next/navigation";
import { apiPublic, currentSession } from "@/lib/api";
import { FormError } from "@/components/FormError";
import { SampleComment } from "@/components/SampleComment";
import { SignInButtons } from "@/components/SignInButtons";
import { Wordmark } from "@/components/Wordmark";

const errors: Record<string, string> = {
  state: "That sign-in attempt expired. Please try again.",
  provider: "The sign-in provider didn't complete. Please try again.",
};

export default async function Login(props: PageProps<"/login">) {
  const { next, error } = await props.searchParams;
  const target = typeof next === "string" && next.startsWith("/") ? next : "/orgs";
  if (await currentSession()) {
    redirect(target);
  }
  const { data } = await apiPublic<{ providers: string[] }>("/auth/providers");
  return (
    <div className="flex min-h-screen flex-wrap">
      <section className="flex min-w-0 grow basis-130 flex-col justify-between gap-12 bg-hero px-16 py-14 text-page">
        <Wordmark onDark />
        <div className="flex max-w-130 flex-col gap-7">
          <h1 className="text-display leading-tight font-bold tracking-tight">What every ticket cost, by category and model.</h1>
          <p className="text-section leading-relaxed text-hero-text">
            line-item captures what your AI coding agents spend, prices it, and attributes it to the work item, with the cost posted to your tracker at every status change. No manual reporting.
          </p>
          <SampleComment />
        </div>
        <p className="text-caption text-faint">An example work item's cost by category. line-item shows this split for your whole org on the Costs page, and per ticket in your tracker.</p>
      </section>
      <section className="flex min-w-0 grow basis-120 items-center justify-center px-8 py-14">
        <div className="flex w-full max-w-100 flex-col gap-7">
          <div className="flex flex-col gap-2">
            <h2 className="text-title font-bold tracking-tight">Sign in</h2>
            <p className="leading-relaxed text-muted">Use your GitHub or Google account. line-item never stores a password.</p>
          </div>
          <FormError message={typeof error === "string" ? errors[error] : undefined} />
          <SignInButtons available={data?.providers ?? []} next={target} />
          <div className="flex flex-col gap-2.5 border-t border-line pt-5 text-sm leading-relaxed text-muted">
            <p>
              <strong className="text-ink">New here?</strong> After signing in you can create an org and become its admin.
            </p>
            <p>
              <strong className="text-ink">Joining a team?</strong> Open the invite link your admin sent. Links are single use and expire.
            </p>
          </div>
          <p className="text-caption text-faint">
            Signing in from <span className="num">line-item login</span>? You&apos;ll approve the CLI on the next screen.
          </p>
        </div>
      </section>
    </div>
  );
}
