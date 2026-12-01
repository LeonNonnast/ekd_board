import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { useI18n } from "vue-i18n";
import { getConsent, getSyncStatus, getPreferences } from "../api/client";
export function useRetention() {
  const { locale } = useI18n();
  const consent = useQuery({
    queryKey: computed(() => ["sync-consent", locale.value]),
    queryFn: ({ signal }) => getConsent(locale.value, signal),
    staleTime: 0,
  });
  const status = useQuery({
    queryKey: ["sync-status"],
    queryFn: ({ signal }) => getSyncStatus(signal),
    refetchInterval: 30000,
    refetchIntervalInBackground: false,
  });
  const preferences = useQuery({
    queryKey: ["retention-preferences"],
    queryFn: ({ signal }) => getPreferences(signal),
    staleTime: 0,
  });
  const enabled = computed(() => consent.data.value?.enabled === true);
  const declined = computed(
    () =>
      !!preferences.data.value?.offerDeclinedUntil &&
      Date.parse(preferences.data.value.offerDeclinedUntil) > Date.now(),
  );
  return { consent, status, preferences, enabled, declined };
}
