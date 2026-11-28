import { redirect } from "next/navigation";
import { apiPublic, currentSession } from "@/lib/api";
import { SignInButtons } from "@/components/SignInButtons";
import { FormError } from "@/components/FormError";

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
    <div className="mx-auto flex max-w-sm flex-col gap-6 pt-10">
      <div>
        <h1 className="text-2xl font-semibold">Sign in</h1>
        <p className="mt-1 text-sm text-zinc-500">Track what AI-assisted development costs, per ticket.</p>
      </div>
      <FormError message={typeof error === "string" ? errors[error] : undefined} />
      <SignInButtons providers={data?.providers ?? []} next={target} />
    </div>
  );
}
