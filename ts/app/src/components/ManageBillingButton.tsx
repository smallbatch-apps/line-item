"use client";

import { useState, useTransition } from "react";
import { openBillingPortal } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";

export function ManageBillingButton({ slug }: { slug: string }) {
  const [pending, start] = useTransition();
  const [error, setError] = useState<string>();
  return (
    <div className="flex flex-col gap-1">
      <Button variant="secondary" size="sm" disabled={pending} onClick={() => start(async () => setError((await openBillingPortal(slug)).error))}>
        Invoices, card and cancellation
      </Button>
      <FormError message={error} />
    </div>
  );
}
