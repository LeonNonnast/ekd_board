// First active status wins. Connectivity > unavailable source > budget > age > credentials > retention.
export const statusPriority = [
  "offline",
  "provider",
  "limited",
  "stale",
  "keyExpiring",
  "retentionPaused",
] as const;
export type Status = (typeof statusPriority)[number];
export function selectStatus(active: readonly Status[]): Status | undefined {
  return statusPriority.find((status) => active.includes(status));
}
