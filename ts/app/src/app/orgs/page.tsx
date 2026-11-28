import { redirect } from "next/navigation";
import { currentSession } from "@/lib/api";
import { Card } from "@/components/Card";
import { OrgList } from "@/components/OrgList";
import { CreateOrgForm } from "@/components/CreateOrgForm";

export default async function Orgs() {
  const session = await currentSession();
  if (!session) {
    redirect("/login");
  }
  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-2xl font-semibold">Your orgs</h1>
      <Card title="Orgs">
        <OrgList orgs={session.orgs} />
      </Card>
      <Card title="Create an org">
        <CreateOrgForm />
      </Card>
    </div>
  );
}
