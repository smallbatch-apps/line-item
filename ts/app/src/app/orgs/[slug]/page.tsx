import { api } from "@/lib/api";
import { usd } from "@/lib/format";
import type { WorkItem } from "@/lib/types";
import { Card } from "@/components/Card";
import { CategoryBreakdown } from "@/components/CategoryBreakdown";
import { PageHeader } from "@/components/PageHeader";
import { WorkItemTable } from "@/components/WorkItemTable";

type Categories = { categories: { name: string; cost_pusd: number }[]; total_pusd: number };

export default async function Costs(props: PageProps<"/orgs/[slug]">) {
  const { slug } = await props.params;
  const [{ work_items }, spend] = await Promise.all([
    api<{ work_items: WorkItem[] }>(`/v1/orgs/${slug}/work-items`),
    api<Categories>(`/v1/orgs/${slug}/categories`),
  ]);
  return (
    <>
      <PageHeader title="Costs" description="AI coding spend by work item, priced at public list rates." />
      <Card title={`Spend by category · ${usd(spend.total_pusd)}`} aside="All time. Cache reads count toward what the context held">
        <CategoryBreakdown lines={spend.categories} total={spend.total_pusd} />
      </Card>
      <Card title="Work items" aside="Most recently active first" flush>
        <WorkItemTable slug={slug} items={work_items} />
      </Card>
    </>
  );
}
