import type { ReactNode } from "react";
import { Wordmark } from "./Wordmark";

// The frame for pages outside the app shell: device approval, invites,
// choosing an org.
export function CenteredCard({ title, description, children }: { title: string; description?: ReactNode; children?: ReactNode }) {
  return (
    <div className="flex min-h-screen items-center justify-center px-8 py-14">
      <div className="flex w-full max-w-100 flex-col gap-7">
        <Wordmark />
        <div className="flex flex-col gap-2">
          <h1 className="text-title font-bold tracking-tight">{title}</h1>
          {description && <p className="text-sm leading-relaxed text-muted">{description}</p>}
        </div>
        {children}
      </div>
    </div>
  );
}
