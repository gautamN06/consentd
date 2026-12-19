import type { ConsentRequest, DecideRequest, DecideResponse, DecisionRecord } from "./types";

const BASE = "http://localhost:8080";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, init);
  if (!res.ok) {
    // Go API returns errors as {"error": "..."}
    const body = await res.json().catch(() => null);
    throw new Error(body?.error ?? `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export function decide(req: DecideRequest): Promise<DecideResponse> {
  return request<DecideResponse>("/v1/decide", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
}

export function getDecisions(userId: string, limit = 20): Promise<DecisionRecord[]> {
  const params = new URLSearchParams({ user_id: userId, limit: String(limit) });
  return request<DecisionRecord[]>(`/v1/decisions?${params}`);
}

export async function setConsent(req: ConsentRequest): Promise<void> {
    const res = await fetch(BASE + "/v1/consent", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(req),
    });
    if (!res.ok) {
        const body = await res.json().catch(() => null);
        throw new Error(body?.error ?? `HTTP ${res.status}`)
    }
}

