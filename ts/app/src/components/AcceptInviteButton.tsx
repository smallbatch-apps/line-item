"use client";

import { useState, useTransition } from "react";
import { acceptInvite } from "@/app/actions";
import { Button } from "./Button";
import { FormError } from "./FormError";

export function AcceptInviteButton({ token, orgName }: { token: string; orgName: string }) {
  const [error, setError] = useState<string>();
  const [pending, start] = useTransition();
  return (
    <div className="flex flex-col gap-3">
      <Button disabled={pending} onClick={() => start(async () => setError((await acceptInvite(token)).error))}>
        Join {orgName}
      </Button>
      <FormError message={error} />
    </div>
  );
}
