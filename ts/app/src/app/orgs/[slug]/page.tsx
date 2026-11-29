import { api } from "@/lib/api";
import type { WorkItem } from "@/lib/types";
import { Card } from "@/components/Card";
import { PageHeader } from "@/components/PageHeader";
import { WorkItemTable } from "@/components/WorkItemTable";

export default async function Costs(props: PageProps<"/orgs/[slug]">) {
  const { slug } = await props.params;
  const { work_items } = await api<{ work_items: WorkItem[] }>(`/v1/orgs/${slug}/work-items`);
  return (
    <>
      <PageHeader title="Costs" description="AI coding spend by work item, priced at public list rates." />
      <Card title="Work items" aside="Most recently active first" flush>
        <WorkItemTable items={work_items} />
      </Card>
    </>
  );
}
