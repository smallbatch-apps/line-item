"use client";

import { useTransition } from "react";
import { disconnectJira } from "@/app/actions";
import { Button } from "./Button";

export function DisconnectJiraButton({ slug }: { slug: string }) {
  const [pending, start] = useTransition();
  return (
    <Button
      variant="secondary"
      disabled={pending}
      onClick={() => {
        if (confirm("Disconnect Jira? Costs stop updating there. The field and past comments stay on your tickets.")) {
          start(async () => void (await disconnectJira(slug)));
        }
      }}
    >
      Disconnect Jira
    </Button>
  );
}
