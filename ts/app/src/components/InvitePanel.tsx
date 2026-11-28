"use client";

import { useState, useTransition } from "react";
import { createInvite } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";

// Admins create single-use invite links. The link is the credential, so it is
// shown once here and never stored in readable form.
export function InvitePanel({ slug }: { slug: string }) {
  const [url, setUrl] = useState<string>();
  const [error, setError] = useState<string>();
  const [pending, start] = useTransition();

  const create = () =>
    start(async () => {
      const res = await createInvite(slug);
      setUrl(res.url);
      setError(res.error);
    });

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-zinc-500">Each link works once and expires after 7 days.</p>
      {url && (
        <div className="flex gap-2">
          <input readOnly value={url} className="flex-1 rounded-md border border-zinc-300 bg-transparent px-3 py-2 font-mono text-xs dark:border-zinc-700" />
          <Button variant="secondary" onClick={() => navigator.clipboard.writeText(url)}>
            Copy
          </Button>
        </div>
      )}
      <FormError message={error} />
      <div>
        <Button onClick={create} disabled={pending}>
          {url ? "Create another link" : "Create invite link"}
        </Button>
      </div>
    </div>
  );
}
