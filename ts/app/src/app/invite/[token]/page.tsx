import { apiPublic, currentSession } from "@/lib/api";
import type { OrgSummary } from "@/lib/types";
import { AcceptInviteButton } from "@/components/AcceptInviteButton";
import { CenteredCard } from "@/components/CenteredCard";
import { SignInButtons } from "@/components/SignInButtons";

export default async function Invite(props: PageProps<"/invite/[token]">) {
  const { token } = await props.params;
  const [invite, session, providers] = await Promise.all([
    apiPublic<{ org: OrgSummary; usable: boolean }>(`/v1/invites/${token}`),
    currentSession(),
    apiPublic<{ providers: string[] }>("/auth/providers"),
  ]);

  if (!invite.data) {
    return <CenteredCard title="Invite not found" description="This invite link isn't valid. Ask an admin for a new one." />;
  }
  const { org, usable } = invite.data;
  if (!usable) {
    return <CenteredCard title="Invite already used" description={`This link to ${org.name} has been used or has expired. Ask an admin for a new one.`} />;
  }
  return (
    <CenteredCard title={`Join ${org.name}`} description="You've been invited to track your AI usage in this org.">
      {session ? (
        <AcceptInviteButton token={token} orgName={org.name} />
      ) : (
        <SignInButtons available={providers.data?.providers ?? []} next={`/invite/${token}`} />
      )}
    </CenteredCard>
  );
}
