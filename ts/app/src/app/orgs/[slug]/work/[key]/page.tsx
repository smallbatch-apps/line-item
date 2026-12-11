import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { api, ApiError } from "@/lib/api";
import { count, usd } from "@/lib/format";
import type { WorkItemDetail } from "@/lib/types";
import { Card } from "@/components/Card";
import { CategoryModelTable } from "@/components/CategoryModelTable";
import { ChildItemsTable } from "@/components/ChildItemsTable";
import { DailySpendChart } from "@/components/DailySpendChart";
import { StatTile } from "@/components/StatTile";
import { TokenTypesTable } from "@/components/TokenTypesTable";
import { WorkItemBreadcrumb } from "@/components/WorkItemBreadcrumb";
import { WorkItemHeader } from "@/components/WorkItemHeader";
import { WorkItemPeople } from "@/components/WorkItemPeople";
import { WorkItemRepos } from "@/components/WorkItemRepos";

export async function generateMetadata(props: PageProps<"/orgs/[slug]/work/[key]">): Promise<Metadata> {
  const { key } = await props.params;
  return { title: `${decodeURIComponent(key)} · LineItem` };
}

async function load(slug: string, key: string) {
  try {
    return await api<WorkItemDetail>(`/v1/orgs/${slug}/work-items/${encodeURIComponent(key)}`);
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) notFound();
    throw e;
  }
}

export default async function WorkItemPage(props: PageProps<"/orgs/[slug]/work/[key]">) {
  const { slug, key: rawKey } = await props.params;
  const item = await load(slug, decodeURIComponent(rawKey));
  const rolledUp = item.children.length > 0;
  return (
    <>
      <WorkItemBreadcrumb slug={slug} ancestors={item.ancestors} current={item.key} />
      <WorkItemHeader item={item} />
      <section aria-label="Summary" className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <StatTile tone="hero" label={rolledUp ? "Total, with sub-items" : "Total so far"} value={usd(item.total_pusd)} />
        <StatTile label="Sessions" value={count(item.sessions)} />
        <StatTile label="Inferences" value={count(item.calls)} />
        <StatTile label="People" value={count(item.people.length)} />
      </section>
      <Card title="Spend by day" aside="UTC days, stacked by category">
        <DailySpendChart daily={item.daily} />
      </Card>
      <Card title="Category × model" flush>
        <CategoryModelTable matrix={item.matrix} total={item.total_pusd} />
      </Card>
      {rolledUp && (
        <Card title="Sub-items" aside="Rolled up includes everything beneath each one" flush>
          <ChildItemsTable slug={slug} items={item.children} />
        </Card>
      )}
      <div className="grid items-start gap-7 xl:grid-cols-2">
        <div className="flex flex-col gap-7">
          <Card title="Repositories" flush>
            <WorkItemRepos repos={item.repos} total={item.total_pusd} />
          </Card>
          <Card title="People" flush>
            <WorkItemPeople people={item.people} total={item.total_pusd} />
          </Card>
        </div>
        <Card title="Token types" aside="Thinking is billed as output" flush>
          <TokenTypesTable tokens={item.tokens} />
        </Card>
      </div>
    </>
  );
}
