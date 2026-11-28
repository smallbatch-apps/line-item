import { Button } from "./Button";

// A plain form post through the /api proxy, so the Go server's cookie
// clearing and redirect reach the browser directly.
export function SignOutButton() {
  return (
    <form action="/api/auth/logout" method="post">
      <Button variant="secondary" type="submit">
        Sign out
      </Button>
    </form>
  );
}
