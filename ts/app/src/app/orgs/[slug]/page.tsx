import { notFound } from "next/navigation";
import { api, ApiError, currentSession } from "@/lib/api";
import type { ApiToken, JiraStatus, Member, OrgSummary, WorkItem } from "@/lib/types";
import { Card } from "@/components/Card";
import { MemberList } from "@/components/MemberList";
import { InvitePanel } from "@/components/InvitePanel";
import { TokenList } from "@/components/TokenList";
import { WorkItemTable } from "@/components/WorkItemTable";
import { JiraCard } from "@/components/JiraCard";

async function load(slug: string) {
  try {
    return await Promise.all([
      api<{ org: OrgSummary; members: Member[] }>(`/v1/orgs/${slug}`),
      api<{ tokens: ApiToken[] }>(`/v1/orgs/${slug}/tokens`),
      api<{ work_items: WorkItem[] }>(`/v1/orgs/${slug}/work-items`),
      api<JiraStatus>(`/v1/orgs/${slug}/integrations/jira`),
    ]);
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) {
      notFound();
    }
    throw err;
  }
}

export default async function OrgPage(props: PageProps<"/orgs/[slug]">) {
  const { slug } = await props.params;
  const { jira: outcome } = await props.searchParams;
  const [session, [{ org, members }, { tokens }, { work_items }, jira]] = await Promise.all([currentSession(), load(slug)]);

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold">{org.name}</h1>
        <p className="text-sm text-zinc-500">
          <code className="font-mono">{org.slug}</code> · you are {org.role === "admin" ? "an admin" : "a member"}
        </p>
      </div>
      <Card title="Work items">
        <WorkItemTable items={work_items} />
      </Card>
      <Card title="Jira">
        <JiraCard slug={slug} status={jira} role={org.role} outcome={typeof outcome === "string" ? outcome : undefined} />
      </Card>
      <Card title="Members">
        <MemberList slug={slug} members={members} viewerRole={org.role} viewerId={session?.user.id ?? ""} />
      </Card>
      {org.role === "admin" && (
        <Card title="Invite people">
          <InvitePanel slug={slug} />
        </Card>
      )}
      <Card title="Your CLI tokens">
        <TokenList slug={slug} tokens={tokens} />
      </Card>
    </div>
  );
}
