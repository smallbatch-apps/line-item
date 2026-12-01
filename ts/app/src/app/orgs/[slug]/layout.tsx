import { notFound, redirect } from "next/navigation";
import { currentSession } from "@/lib/api";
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
  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <Sidebar org={org} orgs={session.orgs} user={session.user} />
      <main className="flex min-w-0 max-w-305 flex-1 flex-col gap-7 px-6 pt-8 pb-12 md:px-10">{props.children}</main>
    </div>
  );
}
