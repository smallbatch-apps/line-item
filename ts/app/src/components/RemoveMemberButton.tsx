"use client";

import { useTransition } from "react";
import { removeMember } from "@/app/actions";
import { Button } from "./Button";

export function RemoveMemberButton({ slug, userId, name }: { slug: string; userId: string; name: string }) {
  const [pending, start] = useTransition();
  return (
    <Button
      variant="danger"
      size="sm"
      disabled={pending}
      onClick={() => {
        if (confirm(`Remove ${name}? Their CLI tokens for this org stop working immediately.`)) {
          start(async () => void (await removeMember(slug, userId)));
        }
      }}
    >
      Remove
    </Button>
  );
}
