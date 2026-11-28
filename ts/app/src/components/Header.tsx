import Link from "next/link";
import { currentSession } from "@/lib/api";
import { SignOutButton } from "./SignOutButton";

export async function Header() {
  const session = await currentSession();
  return (
    <header className="border-b border-zinc-200 dark:border-zinc-800">
      <div className="mx-auto flex max-w-4xl items-center justify-between px-6 py-4">
        <Link href="/" className="font-semibold">
          line-item
        </Link>
        {session && (
          <div className="flex items-center gap-4 text-sm">
            <span className="text-zinc-500">{session.user.name}</span>
            <SignOutButton />
          </div>
        )}
      </div>
    </header>
  );
}
