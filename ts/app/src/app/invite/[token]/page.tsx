import { apiPublic, currentSession } from "@/lib/api";
import type { OrgSummary } from "@/lib/types";
import { AcceptInviteButton } from "@/components/AcceptInviteButton";
import { SignInButtons } from "@/components/SignInButtons";

export default async function Invite(props: PageProps<"/invite/[token]">) {
  const { token } = await props.params;
  const [invite, session, providers] = await Promise.all([
    apiPublic<{ org: OrgSummary; usable: boolean }>(`/v1/invites/${token}`),
    currentSession(),
    apiPublic<{ providers: string[] }>("/auth/providers"),
  ]);

  if (!invite.data) {
    return <Message title="Invite not found" body="This invite link isn't valid. Ask an admin for a new one." />;
  }
  const { org, usable } = invite.data;
  if (!usable) {
    return <Message title="Invite already used" body={`This link to ${org.name} has been used or has expired. Ask an admin for a new one.`} />;
  }
  return (
    <div className="mx-auto flex max-w-sm flex-col gap-6 pt-10">
      <div>
        <h1 className="text-2xl font-semibold">Join {org.name}</h1>
        <p className="mt-1 text-sm text-zinc-500">You&apos;ve been invited to track your AI usage in this org.</p>
      </div>
      {session ? (
        <AcceptInviteButton token={token} orgName={org.name} />
      ) : (
        <SignInButtons providers={providers.data?.providers ?? []} next={`/invite/${token}`} />
      )}
    </div>
  );
}

function Message({ title, body }: { title: string; body: string }) {
  return (
    <div className="mx-auto max-w-sm pt-10">
      <h1 className="text-2xl font-semibold">{title}</h1>
      <p className="mt-2 text-sm text-zinc-500">{body}</p>
    </div>
  );
}
