import type { JiraStatus, Role } from "@/lib/types";
import { date } from "@/lib/format";
import { DisconnectJiraButton } from "./DisconnectJiraButton";
import { FormError } from "./FormError";

const outcomes: Record<string, string> = {
  failed: "Connecting Jira didn't complete. Check the server logs, then try again.",
  state: "That connection attempt expired. Please try again.",
};

type Props = { slug: string; status: JiraStatus; role: Role; outcome?: string };

export function JiraCard({ slug, status, role, outcome }: Props) {
  if (!status.available) {
    return <p className="text-sm text-zinc-500">Jira isn&apos;t configured on this server.</p>;
  }
  if (!status.connected) {
    return (
      <div className="flex flex-col gap-3">
        <FormError message={outcome ? outcomes[outcome] : undefined} />
        <p className="text-sm text-zinc-500">
          Connecting adds an &ldquo;AI cost (USD)&rdquo; field to your Jira site and posts a cost breakdown on each ticket whenever its status changes. It needs a Jira admin.
        </p>
        {role === "admin" && (
          <div>
            <a
              href={`/api/integrations/jira/start?org=${encodeURIComponent(slug)}`}
              className="inline-block rounded-md bg-zinc-900 px-3 py-1.5 text-sm font-medium text-white hover:bg-zinc-700 dark:bg-zinc-100 dark:text-zinc-900 dark:hover:bg-zinc-300"
            >
              Connect Jira
            </a>
          </div>
        )}
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-3 text-sm">
      <dl className="grid grid-cols-3 gap-y-2">
        <dt className="text-zinc-500">Site</dt>
        <dd className="col-span-2">
          <a href={status.site_url} className="underline">
            {status.site_url}
          </a>
        </dd>
        <dt className="text-zinc-500">Cost field</dt>
        <dd className="col-span-2">{status.field_ready ? status.field_name : "not created yet"}</dd>
        <dt className="text-zinc-500">Projects</dt>
        <dd className="col-span-2 font-mono">{status.projects?.join(", ") || "none"}</dd>
        <dt className="text-zinc-500">Webhook</dt>
        <dd className="col-span-2">{status.webhook_expires_at ? `active, renews before ${date(status.webhook_expires_at)}` : "not registered"}</dd>
      </dl>
      {role === "admin" && (
        <div>
          <DisconnectJiraButton slug={slug} />
        </div>
      )}
    </div>
  );
}
