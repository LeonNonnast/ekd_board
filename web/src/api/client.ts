import type { components, operations } from "./gen/schema";
import { errorState, states, type ErrorCode } from "../ux/states";
export type Me = components["schemas"]["Me"];
export type Installation = components["schemas"]["Installation"];
export class ApiError extends Error {
  readonly state;
  readonly code: ErrorCode;
  readonly occurredAt = new Date().toISOString();
  readonly requestId: string;
  constructor(
    code: unknown,
    readonly retryAfterSeconds = 0,
    requestId: unknown = "",
  ) {
    super("Request failed");
    this.code =
      typeof code === "string" && Object.hasOwn(states, code)
        ? (code as ErrorCode)
        : "internal_error";
    this.state = errorState(this.code);
    this.requestId =
      typeof requestId === "string" && /^[a-f0-9]{32}$/.test(requestId)
        ? requestId
        : "";
  }
}
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, {
      ...init,
      credentials: "same-origin",
      cache: "no-store",
      redirect: "error",
    });
  } catch (error) {
    if (init?.signal?.aborted) throw error;
    throw new ApiError("provider_unavailable");
  }
  if (!response.ok) {
    const body: unknown = await response.json().catch(() => undefined);
    if (body && typeof body === "object" && "code" in body) {
      const retry =
        "retryAfterSeconds" in body &&
        typeof body.retryAfterSeconds === "number"
          ? Math.max(0, body.retryAfterSeconds)
          : 0;
      throw new ApiError(
        body.code,
        retry,
        "requestId" in body ? body.requestId : "",
      );
    }
    throw new ApiError("internal_error");
  }
  return response.json() as Promise<T>;
}
// Generated P2-T4 operation types are the single wire contract. The key is never
// a query/mutation variable and never enters TanStack's cache or error objects.
export function login(
  apiKey: string,
  signal: AbortSignal,
  confirmKeyChange = false,
) {
  const body: operations["Login"]["requestBody"]["content"]["application/json"] =
    { apiKey, confirmKeyChange };
  return request<Me>("/v1/auth/login", {
    method: "POST",
    signal,
    headers: { "Content-Type": "application/json", "X-CSRF-Protection": "1" },
    body: JSON.stringify(body),
  });
}
export const getMe = (signal?: AbortSignal) =>
  request<Me>("/v1/me", { signal });
export const getInstallations = (signal?: AbortSignal) =>
  request<Installation[]>("/v1/installations", { signal });
export type Preferences = components["schemas"]["Preferences"];
export type Series = components["schemas"]["Series"];
export const getPreferences = (signal?: AbortSignal) =>
  request<Preferences>("/v1/preferences", { signal });
export const savePreferences = (value: Preferences, signal?: AbortSignal) =>
  request<Preferences>("/v1/preferences", {
    method: "PUT",
    signal,
    headers: { "Content-Type": "application/json", "X-CSRF-Protection": "1" },
    body: JSON.stringify(value),
  });
export const getToday = (
  id: string,
  signal?: AbortSignal,
  channels = ["pv", "total_load", "grid_import", "grid_export"],
) => {
  const date = new Intl.DateTimeFormat("sv-SE", {
    timeZone: "Europe/Berlin",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date());
  return request<Series>(
    `/v1/installations/${encodeURIComponent(id)}/series?period=day&date=${date}&channels=${channels.join(",")}`,
    { signal },
  );
};
export const refreshLive = (id: string, signal?: AbortSignal) =>
  request<components["schemas"]["LiveEvent"]>(
    `/v1/installations/${encodeURIComponent(id)}/live/refresh`,
    {
      method: "POST",
      signal,
      headers: { "X-CSRF-Protection": "1", "X-User-Activity": "1" },
    },
  );

export type Kpis = components["schemas"]["Kpis"];
export type KpiDefinition = components["schemas"]["KpiDefinition"];
export const getDefinitions = (signal?: AbortSignal) =>
  request<KpiDefinition[]>("/v1/kpis/definitions", { signal });
export function getHistory(
  id: string,
  period: components["schemas"]["Period"],
  date: string,
  channels: components["schemas"]["Channel"][],
  signal?: AbortSignal,
) {
  const query = new URLSearchParams({
    period,
    date,
    channels: channels.join(","),
  });
  return request<Series>(
    `/v1/installations/${encodeURIComponent(id)}/series?${query}`,
    { signal },
  );
}
export function getHistoryKpis(
  id: string,
  period: components["schemas"]["Period"],
  date: string,
  ids: string[],
  signal?: AbortSignal,
) {
  const query = new URLSearchParams({ period, date, ids: ids.join(",") });
  return request<Kpis>(
    `/v1/installations/${encodeURIComponent(id)}/kpis?${query}`,
    { signal },
  );
}

export type Tariffs = components["schemas"]["Tariffs"];
export type Settings = components["schemas"]["Settings"];
const installationPath = (id: string, suffix: string) =>
  `/v1/installations/${encodeURIComponent(id)}/${suffix}`;
export const getTariffs = (id: string, signal?: AbortSignal) =>
  request<Tariffs>(installationPath(id, "tariffs"), { signal });
export const getSettings = (id: string, signal?: AbortSignal) =>
  request<Settings>(installationPath(id, "settings"), { signal });
export const saveTariffs = (id: string, value: Tariffs, signal?: AbortSignal) =>
  request<Tariffs>(installationPath(id, "tariffs"), {
    method: "PUT",
    signal,
    headers: { "Content-Type": "application/json", "X-CSRF-Protection": "1" },
    body: JSON.stringify(value),
  });
export const saveSettings = (
  id: string,
  value: Settings,
  signal?: AbortSignal,
) =>
  request<Settings>(installationPath(id, "settings"), {
    method: "PUT",
    signal,
    headers: { "Content-Type": "application/json", "X-CSRF-Protection": "1" },
    body: JSON.stringify(value),
  });
export const logout = () =>
  fetch("/v1/auth/logout", {
    method: "POST",
    credentials: "same-origin",
    headers: { "X-CSRF-Protection": "1" },
  });

export type SyncConsent = components["schemas"]["SyncConsent"];
export const getConsent = (language: string, signal?: AbortSignal) =>
  request<SyncConsent>(`/v1/sync-consent`, {
    signal,
    headers: { "Accept-Language": language },
  });
export const getSyncStatus = (signal?: AbortSignal) =>
  request<components["schemas"]["SyncStatus"]>("/v1/sync-status", { signal });
export const changeConsent = (value: components["schemas"]["ConsentChange"]) =>
  request<SyncConsent>("/v1/sync-consent", {
    method: "PUT",
    headers: { "Content-Type": "application/json", "X-CSRF-Protection": "1" },
    body: JSON.stringify(value),
  });

export const createExport = (language: string, signal?: AbortSignal) =>
  request<components["schemas"]["Export"]>("/v1/export", {
    method: "POST",
    signal,
    headers: { "X-CSRF-Protection": "1", "Accept-Language": language },
  });
export const deleteAccount = async (signal?: AbortSignal) => {
  const response = await fetch("/v1/account", {
    method: "DELETE",
    signal,
    credentials: "same-origin",
    cache: "no-store",
    redirect: "error",
    headers: { "X-CSRF-Protection": "1" },
  });
  if (!response.ok) {
    const body: unknown = await response.json().catch(() => undefined);
    throw new ApiError(
      body && typeof body === "object" && "code" in body
        ? body.code
        : "internal_error",
    );
  }
};
