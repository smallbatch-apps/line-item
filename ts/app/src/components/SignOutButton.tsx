// A plain form post through the /api proxy, so the Go server's cookie
// clearing and redirect reach the browser directly.
export function SignOutButton() {
  return (
    <form action="/api/auth/logout" method="post">
      <button type="submit" aria-label="Sign out" title="Sign out" className="flex size-9 cursor-pointer items-center justify-center rounded-lg text-muted hover:bg-hover hover:text-ink">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
          <path d="M15 4h4v16h-4M10 8l-4 4 4 4M6 12h10" />
        </svg>
      </button>
    </form>
  );
}
