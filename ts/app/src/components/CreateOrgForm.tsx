"use client";

import { useActionState } from "react";
import { createOrg } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";

export function CreateOrgForm() {
  const [state, action, pending] = useActionState(createOrg, {});
  return (
    <form action={action} className="flex flex-col gap-3">
      <input
        name="name"
        required
        placeholder="Org name"
        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
      />
      <FormError message={state.error} />
      <div>
        <Button type="submit" disabled={pending}>
          {pending ? "Creating…" : "Create org"}
        </Button>
      </div>
    </form>
  );
}
