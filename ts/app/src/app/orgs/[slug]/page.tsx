import { api, currentSession } from "@/lib/api";
import { repoName } from "@/lib/format";
import { periods } from "@/lib/periods";
import type { Costs } from "@/lib/types";
import { Card } from "@/components/Card";
import { CostFilters } from "@/components/CostFilters";
import { CostTiles } from "@/components/CostTiles";
import { DailySpendChart } from "@/components/DailySpendChart";
import { PageHeader } from "@/components/PageHeader";
import { WorkItemsCard } from "@/components/WorkItemsCard";

function one(v: string | string[] | undefined) {
  return typeof v === "string" ? v : "";
}

export default async function CostsPage(props: PageProps<"/orgs/[slug]">) {
  const { slug } = await props.params;
  const search = await props.searchParams;
  const period = periods.some((p) => p.id === one(search.period)) ? one(search.period) : "30d";
  const query = new URLSearchParams({ period });
  if (one(search.person)) query.set("person", one(search.person));
  if (one(search.project)) query.set("project", one(search.project));
  if (one(search.repo)) query.set("repo", one(search.repo));

  const [costs, session] = await Promise.all([api<Costs>(`/v1/orgs/${slug}/costs?${query}`), currentSession()]);
  const orgName = session?.orgs.find((o) => o.slug === slug)?.name ?? slug;
  const who = costs.people.find((p) => p.id === one(search.person))?.name ?? "everyone";
  const summary = [orgName, periods.find((p) => p.id === period)!.label, who, one(search.project), one(search.repo) && repoName(one(search.repo))].filter(Boolean).join(" · ");

  return (
    <>
      <PageHeader title="Costs" description={summary} />
      <CostFilters period={period} people={costs.people} projects={costs.projects} repos={costs.repos} />
      <CostTiles slug={slug} costs={costs} />
      <Card title="Spend over time" aside="UTC days, stacked by category">
        <DailySpendChart daily={costs.daily} from={costs.since} to={costs.until} />
      </Card>
      <WorkItemsCard slug={slug} costs={costs} />
    </>
  );
}
