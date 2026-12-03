import { notFound, redirect } from "next/navigation";
import { api, currentSession } from "@/lib/api";
import type { Billing } from "@/lib/types";
import { BillingNotice } from "@/components/BillingNotice";
import { Sidebar } from "@/components/Sidebar";

export default async function OrgLayout(props: LayoutProps<"/orgs/[slug]">) {
  const { slug } = await props.params;
  const session = await currentSession();
  if (!session) {
    redirect("/login");
  }
  const org = session.orgs.find((o) => o.slug === slug);
  if (!org) {
    notFound();
  }
  const billing = await api<Billing>(`/v1/orgs/${slug}/billing`);
  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <Sidebar org={org} orgs={session.orgs} user={session.user} />
      <main className="flex min-w-0 max-w-305 flex-1 flex-col gap-7 px-6 pt-8 pb-12 md:px-10">
        <BillingNotice slug={slug} billing={billing} role={org.role} />
        {props.children}
      </main>
    </div>
  );
}
