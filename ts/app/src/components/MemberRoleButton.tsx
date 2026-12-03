"use client";

import { useTransition } from "react";
import { setMemberRole } from "@/app/actions";
import type { Role } from "@/lib/types";
import { Button } from "./Button";

export function MemberRoleButton({ slug, userId, role }: { slug: string; userId: string; role: Role }) {
  const [pending, start] = useTransition();
  const next: Role = role === "admin" ? "member" : "admin";
  return (
    <Button variant="secondary" size="sm" disabled={pending} onClick={() => start(async () => void (await setMemberRole(slug, userId, next)))}>
      {next === "admin" ? "Make admin" : "Make member"}
    </Button>
  );
}
