"use client";

import { useState, useTransition } from "react";
import { choosePlan } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";

export function ChoosePlanButton({ slug, plan, label }: { slug: string; plan: string; label: string }) {
  const [pending, start] = useTransition();
  const [error, setError] = useState<string>();
  return (
    <div className="flex flex-col items-end gap-1">
      <Button size="sm" disabled={pending} onClick={() => start(async () => setError((await choosePlan(slug, plan)).error))}>
        {label}
      </Button>
      <FormError message={error} />
    </div>
  );
}
