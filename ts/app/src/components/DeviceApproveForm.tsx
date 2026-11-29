"use client";

import { useActionState } from "react";
import { approveDevice } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";
import { TextInput } from "./TextInput";

export function DeviceApproveForm({ code }: { code: string }) {
  const [state, action, pending] = useActionState(approveDevice, {});
  if (state.ok) {
    return (
      <div role="status" className="rounded-xl border border-accent-line bg-accent-tint px-5 py-4 text-sm text-accent-strong">
        <p className="font-semibold">CLI approved</p>
        <p className="text-caption">You can close this tab and return to your terminal.</p>
      </div>
    );
  }
  return (
    <form action={action} className="flex flex-col gap-3">
      <label className="flex flex-col gap-1.5 text-caption font-medium text-ink-2">
        Code shown in your terminal
        <TextInput name="code" defaultValue={code} required placeholder="XXXX-XXXX" className="num text-lg tracking-widest" />
      </label>
      <FormError message={state.error} />
      <Button type="submit" disabled={pending}>
        Approve sign-in
      </Button>
    </form>
  );
}
