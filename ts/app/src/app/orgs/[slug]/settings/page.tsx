import { api } from "@/lib/api";
import type { ApiToken, Billing, JiraStatus, OrgSummary } from "@/lib/types";
import { BillingCard } from "@/components/BillingCard";
import { Card } from "@/components/Card";
import { JiraCard } from "@/components/JiraCard";
import { PageHeader } from "@/components/PageHeader";
import { ReadOnlyField } from "@/components/ReadOnlyField";
import { TokenList } from "@/components/TokenList";

export default async function Settings(props: PageProps<"/orgs/[slug]/settings">) {
  const { slug } = await props.params;
  const { jira: outcome } = await props.searchParams;
  const [{ org }, { tokens }, jira, billing] = await Promise.all([
    api<{ org: OrgSummary }>(`/v1/orgs/${slug}`),
    api<{ tokens: ApiToken[] }>(`/v1/orgs/${slug}/tokens`),
    api<JiraStatus>(`/v1/orgs/${slug}/integrations/jira`),
    api<Billing>(`/v1/orgs/${slug}/billing`),
  ]);
  return (
    <div className="flex max-w-250 flex-col gap-7">
      <PageHeader title="Settings" description={org.name} />
      <Card title="Organization">
        <div className="flex flex-wrap gap-3">
          <ReadOnlyField label="Name" value={org.name} />
          <ReadOnlyField
            label={
              <span>
                Org ID for <span className="num text-xs">LINE_ITEM_ORG</span>
              </span>
            }
            value={org.slug}
            mono
          />
        </div>
      </Card>
      {billing.state.enabled && (
        <Card title="Billing" aside="Seats are org members, admins included">
          <BillingCard slug={slug} billing={billing} role={org.role} />
        </Card>
      )}
      <Card title="Tracker" aside="Optional. Without one, costs are still tracked here by work item key">
        <JiraCard slug={slug} status={jira} role={org.role} outcome={typeof outcome === "string" ? outcome : undefined} />
      </Card>
      <Card title="Your CLI tokens" aside="One per org, issued when you approve line-item login" flush>
        <TokenList slug={slug} tokens={tokens} />
      </Card>
    </div>
  );
}
