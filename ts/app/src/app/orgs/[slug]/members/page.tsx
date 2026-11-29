import { api, currentSession } from "@/lib/api";
import type { Member, OrgSummary } from "@/lib/types";
import { Card } from "@/components/Card";
import { InviteHeader } from "@/components/InvitePanel";
import { MemberList } from "@/components/MemberList";
import { PageHeader } from "@/components/PageHeader";

const description = "Admins invite and remove members and connect trackers. Members get CLI tokens and view costs.";

export default async function Members(props: PageProps<"/orgs/[slug]/members">) {
  const { slug } = await props.params;
  const [session, { org, members }] = await Promise.all([currentSession(), api<{ org: OrgSummary; members: Member[] }>(`/v1/orgs/${slug}`)]);
  return (
    <>
      {org.role === "admin" ? <InviteHeader slug={slug} orgName={org.name} description={description} /> : <PageHeader title="Members" description={description} />}
      <Card title={`People · ${members.length}`} flush>
        <MemberList slug={slug} members={members} viewerRole={org.role} viewerId={session?.user.id ?? ""} />
      </Card>
    </>
  );
}
