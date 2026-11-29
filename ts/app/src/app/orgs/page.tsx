import { redirect } from "next/navigation";
import { currentSession } from "@/lib/api";
import { CenteredCard } from "@/components/CenteredCard";
import { CreateOrgForm } from "@/components/CreateOrgForm";
import { OrgList } from "@/components/OrgList";

export default async function Orgs() {
  const session = await currentSession();
  if (!session) {
    redirect("/login");
  }
  return (
    <CenteredCard title="Your orgs" description={`Signed in as ${session.user.name}.`}>
      <OrgList orgs={session.orgs} />
      <div className="border-t border-line pt-6">
        <CreateOrgForm />
      </div>
    </CenteredCard>
  );
}
