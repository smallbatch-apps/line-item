"use client";

import { useTransition } from "react";
import { revokeToken } from "@/app/actions";
import { Button } from "./Button";

export function RevokeTokenButton({ slug, id }: { slug: string; id: string }) {
  const [pending, start] = useTransition();
  return (
    <Button variant="danger" size="sm" disabled={pending} onClick={() => start(async () => void (await revokeToken(slug, id)))}>
      Revoke
    </Button>
  );
}
