import type { JiraStatus, Role } from "@/lib/types";
import { date } from "@/lib/format";
import { buttonClasses } from "./Button";
import { DisconnectJiraButton } from "./DisconnectJiraButton";
import { FormError } from "./FormError";
import { Pill } from "./Pill";

const outcomes: Record<string, string> = {
  failed: "Connecting Jira didn't complete. Check the server logs, then try again.",
  state: "That connection attempt expired. Please try again.",
};

type Props = { slug: string; status: JiraStatus; role: Role; outcome?: string };

export function JiraCard({ slug, status, role, outcome }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <FormError message={outcome ? outcomes[outcome] : undefined} />
      <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-line px-5 py-4.5">
        <div className="flex flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-2.5">
            <span className="font-semibold">Jira</span>
            {status.connected && (
              <Pill tone="ok">
                <span aria-hidden="true" className="size-1.5 rounded-full bg-ok-ink" />
                Connected
              </Pill>
            )}
          </div>
          <Details status={status} />
        </div>
        <Action slug={slug} status={status} role={role} />
      </div>
    </div>
  );
}

function Details({ status }: { status: JiraStatus }) {
  if (!status.available) {
    return <span className="text-caption text-muted">Jira isn&apos;t configured on this server.</span>;
  }
  if (!status.connected) {
    return (
      <span className="max-w-xl text-caption text-muted">
        Adds an &ldquo;AI cost (USD)&rdquo; field to your Jira site and posts a cost breakdown on each ticket whenever its status changes. Needs a Jira admin.
      </span>
    );
  }
  return (
    <>
      <span className="num text-caption text-ink-2">{status.site_url?.replace("https://", "")}</span>
      <span className="text-caption text-muted">
        {status.webhook_expires_at ? `Webhook registered · renews automatically before ${date(status.webhook_expires_at)}` : "Webhook not registered"}
      </span>
      <span className="text-caption text-muted">
        {status.field_ready ? `Field "${status.field_name}"` : "Cost field not created yet"} · spaces <span className="num">{status.projects?.join(", ") || "none"}</span>
      </span>
    </>
  );
}

function Action({ slug, status, role }: { slug: string; status: JiraStatus; role: Role }) {
  if (role !== "admin" || !status.available) {
    return null;
  }
  if (status.connected) {
    return <DisconnectJiraButton slug={slug} />;
  }
  return (
    <a href={`/api/integrations/jira/start?org=${encodeURIComponent(slug)}`} className={`${buttonClasses("primary")} hover:text-white`}>
      Connect Jira
    </a>
  );
}
