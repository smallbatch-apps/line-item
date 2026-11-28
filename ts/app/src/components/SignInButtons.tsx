const labels: Record<string, string> = { github: "Continue with GitHub", google: "Continue with Google" };

export function SignInButtons({ providers, next }: { providers: string[]; next: string }) {
  if (providers.length === 0) {
    return <p className="text-sm text-zinc-500">No sign-in providers are configured on the server.</p>;
  }
  return (
    <div className="flex flex-col gap-3">
      {providers.map((p) => (
        <a
          key={p}
          href={`/api/auth/${p}/start?next=${encodeURIComponent(next)}`}
          className="rounded-md border border-zinc-300 px-4 py-2 text-center text-sm font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
        >
          {labels[p] ?? p}
        </a>
      ))}
    </div>
  );
}
