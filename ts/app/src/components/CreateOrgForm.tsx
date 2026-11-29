"use client";

import { useActionState } from "react";
import { createOrg } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";
import { TextInput } from "./TextInput";

export function CreateOrgForm() {
  const [state, action, pending] = useActionState(createOrg, {});
  return (
    <form action={action} className="flex flex-col gap-3">
      <label className="flex flex-col gap-1.5 text-caption font-medium text-ink-2">
        New org name
        <TextInput name="name" required placeholder="Acme Platform" />
      </label>
      <FormError message={state.error} />
      <Button type="submit" disabled={pending}>
        {pending ? "Creating…" : "Create org"}
      </Button>
    </form>
  );
}
