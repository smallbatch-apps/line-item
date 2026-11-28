"use client";

import { useActionState } from "react";
import { approveDevice } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";

export function DeviceApproveForm({ code }: { code: string }) {
  const [state, action, pending] = useActionState(approveDevice, {});
  if (state.ok) {
    return <p className="text-sm">Approved. You can close this tab and return to your terminal.</p>;
  }
  return (
    <form action={action} className="flex flex-col gap-3">
      <p className="text-sm text-zinc-500">Check this matches the code shown in your terminal.</p>
      <input
        name="code"
        defaultValue={code}
        required
        placeholder="XXXX-XXXX"
        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 font-mono text-lg tracking-widest dark:border-zinc-700"
      />
      <FormError message={state.error} />
      <div>
        <Button type="submit" disabled={pending}>
          Approve sign-in
        </Button>
      </div>
    </form>
  );
}
