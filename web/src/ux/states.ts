import type { components } from "../api/gen/schema";
export type ErrorCode = components["schemas"]["ErrorCode"];
export type Action =
  "key" | "help" | "wait" | "retry" | "login" | "live" | "reload";
export const states = {
  key_invalid: { key: "auth.invalid", action: "key" },
  key_expired: { key: "auth.expiredKey", action: "help" },
  key_forbidden: { key: "auth.forbidden", action: "help" },
  no_installation: { key: "auth.noInstallation", action: "key" },
  scope_revoked: { key: "auth.revoked", action: "key" },
  service_starting: { key: "auth.starting", action: "wait" },
  api_rate_limited: { key: "auth.apiLimit", action: "wait" },
  provider_rate_limited: { key: "auth.providerLimit", action: "wait" },
  provider_unavailable: { key: "auth.unavailable", action: "retry" },
  login_rate_limited: { key: "auth.loginLimit", action: "wait" },
  session_expired: { key: "auth.welcome", action: "login" },
  tariff_overlap: { key: "money.overlap", action: "retry" },
  account_conflict: { key: "auth.conflict", action: "live" },
  continuity_required: { key: "auth.continuity", action: "live" },
  account_mismatch: { key: "auth.mismatch", action: "key" },
  invalid_request: { key: "auth.format", action: "key" },
  csrf_rejected: { key: "auth.origin", action: "reload" },
  not_found: { key: "auth.notFound", action: "key" },
  internal_error: { key: "auth.unknown", action: "retry" },
  not_implemented: { key: "auth.unavailable", action: "retry" },
} as const satisfies Record<ErrorCode, { key: string; action: Action }>;
export const actionKeys: Record<Action, string> = {
  key: "auth.otherKey",
  help: "auth.openHelp",
  wait: "auth.wait",
  retry: "auth.retry",
  reload: "auth.reload",
  login: "auth.signIn",
  live: "auth.viewCurrent",
};
export function errorState(code: unknown) {
  return typeof code === "string" && Object.hasOwn(states, code)
    ? states[code as ErrorCode]
    : states.internal_error;
}
