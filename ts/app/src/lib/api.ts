import "server-only";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import type { Session } from "./types";

const apiUrl = process.env.API_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

// api calls the Go server as the signed-in user by forwarding their session
// cookie. A missing or expired session sends them to sign in.
export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const cookieHeader = (await cookies()).toString();
  const res = await fetch(`${apiUrl}${path}`, {
    ...init,
    cache: "no-store",
    headers: {
      ...init.headers,
      cookie: cookieHeader,
      ...(init.body ? { "content-type": "application/json" } : {}),
    },
  });
  if (res.status === 401) {
    redirect("/login");
  }
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new ApiError(res.status, body.error ?? res.statusText);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return res.json();
}

// apiPublic calls an endpoint that doesn't need a session.
export async function apiPublic<T>(path: string): Promise<{ status: number; data?: T }> {
  const res = await fetch(`${apiUrl}${path}`, { cache: "no-store" });
  return { status: res.status, data: res.ok ? await res.json() : undefined };
}

// currentSession returns the signed-in user, or null when signed out.
export async function currentSession(): Promise<Session | null> {
  const cookieHeader = (await cookies()).toString();
  const res = await fetch(`${apiUrl}/v1/session`, { cache: "no-store", headers: { cookie: cookieHeader } });
  return res.ok ? res.json() : null;
}
