"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { api, ApiError } from "@/lib/api";
import type { ActionResult, OrgSummary, Role } from "@/lib/types";

function failure(err: unknown): ActionResult {
  if (err instanceof ApiError) {
    return { error: err.message };
  }
  throw err;
}

export async function createOrg(_: ActionResult, form: FormData): Promise<ActionResult> {
  let org: OrgSummary;
  try {
    org = await api<OrgSummary>("/v1/orgs", {
      method: "POST",
      body: JSON.stringify({ name: form.get("name"), slug: form.get("slug") || "" }),
    });
  } catch (err) {
    return failure(err);
  }
  redirect(`/orgs/${org.slug}`);
}

export async function createInvite(slug: string): Promise<ActionResult> {
  try {
    const { url } = await api<{ url: string }>(`/v1/orgs/${slug}/invites`, { method: "POST" });
    return { url };
  } catch (err) {
    return failure(err);
  }
}

export async function removeMember(slug: string, userId: string): Promise<ActionResult> {
  try {
    await api(`/v1/orgs/${slug}/members/${userId}`, { method: "DELETE" });
  } catch (err) {
    return failure(err);
  }
  revalidatePath(`/orgs/${slug}/members`);
  return { ok: true };
}

export async function revokeToken(slug: string, id: string): Promise<ActionResult> {
  try {
    await api(`/v1/tokens/${id}`, { method: "DELETE" });
  } catch (err) {
    return failure(err);
  }
  revalidatePath(`/orgs/${slug}/settings`);
  return { ok: true };
}

export async function acceptInvite(token: string): Promise<ActionResult> {
  let slug: string;
  try {
    ({ org_slug: slug } = await api<{ org_slug: string }>(`/v1/invites/${token}/accept`, { method: "POST" }));
  } catch (err) {
    return failure(err);
  }
  redirect(`/orgs/${slug}`);
}

export async function approveDevice(_: ActionResult, form: FormData): Promise<ActionResult> {
  try {
    await api("/v1/device/approve", { method: "POST", body: JSON.stringify({ user_code: form.get("code") }) });
  } catch (err) {
    return failure(err);
  }
  return { ok: true };
}

export async function choosePlan(slug: string, plan: string): Promise<ActionResult> {
  let url: string;
  try {
    ({ url } = await api<{ url: string }>(`/v1/orgs/${slug}/billing/plan`, { method: "POST", body: JSON.stringify({ plan }) }));
  } catch (err) {
    return failure(err);
  }
  redirect(url);
}

export async function openBillingPortal(slug: string): Promise<ActionResult> {
  let url: string;
  try {
    ({ url } = await api<{ url: string }>(`/v1/orgs/${slug}/billing/portal`, { method: "POST" }));
  } catch (err) {
    return failure(err);
  }
  redirect(url);
}

export async function setMemberRole(slug: string, userId: string, role: Role): Promise<ActionResult> {
  try {
    await api(`/v1/orgs/${slug}/members/${userId}/role`, { method: "PUT", body: JSON.stringify({ role }) });
  } catch (err) {
    return failure(err);
  }
  revalidatePath(`/orgs/${slug}/members`);
  return { ok: true };
}

export async function disconnectJira(slug: string): Promise<ActionResult> {
  try {
    await api(`/v1/orgs/${slug}/integrations/jira`, { method: "DELETE" });
  } catch (err) {
    return failure(err);
  }
  revalidatePath(`/orgs/${slug}/settings`);
  return { ok: true };
}
