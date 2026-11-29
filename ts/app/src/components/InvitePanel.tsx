"use client";

import { useState, useTransition } from "react";
import { createInvite } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";
import { PageHeader } from "./PageHeader";

// The Members header for admins: a button that creates a single-use invite
// link, shown once in a banner. Only its hash is stored, so it can't be
// shown again later.
export function InviteHeader({ slug, orgName, description }: { slug: string; orgName: string; description: string }) {
  const [url, setUrl] = useState<string>();
  const [error, setError] = useState<string>();
  const [copied, setCopied] = useState(false);
  const [pending, start] = useTransition();

  const create = () =>
    start(async () => {
      const res = await createInvite(slug);
      setUrl(res.url);
      setError(res.error);
      setCopied(false);
    });

  const action = (
    <Button onClick={create} disabled={pending}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" aria-hidden="true">
        <path d="M12 5v14M5 12h14" />
      </svg>
      {url ? "Create another link" : "Create invite link"}
    </Button>
  );

  return (
    <>
      <PageHeader title="Members" description={description} action={action} />
      <FormError message={error} />
      {url && (
        <section aria-live="polite" className="flex flex-col gap-3 rounded-xl border border-accent-line bg-accent-tint px-6 py-5">
          <div className="flex flex-wrap justify-between gap-2 text-accent-strong">
            <h2 className="font-semibold">New invite link</h2>
            <span className="text-caption">Single use · expires in 7 days · not tied to an email</span>
          </div>
          <div className="flex flex-wrap gap-2">
            <label className="flex min-w-0 grow basis-80">
              <span className="sr-only">Invite link</span>
              <input readOnly value={url} className="num h-11 min-w-0 flex-1 rounded-lg border border-accent-line bg-surface px-3.5 text-sm text-ink" />
            </label>
            <Button
              variant="secondary"
              onClick={() => {
                navigator.clipboard.writeText(url);
                setCopied(true);
              }}
            >
              {copied ? "Copied" : "Copy link"}
            </Button>
          </div>
          <p className="text-caption text-accent-strong">Anyone who opens it can join {orgName} as a member, so send it privately.</p>
        </section>
      )}
    </>
  );
}
