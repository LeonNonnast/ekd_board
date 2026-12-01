<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useQuery } from "@tanstack/vue-query";
import { getMe } from "../api/client";
import { useRetention } from "./state";
const { t, locale } = useI18n();
const { status, enabled } = useRetention();
const me = useQuery({
  queryKey: ["me"],
  queryFn: ({ signal }) => getMe(signal),
});
const expiring = computed(() => {
  const date = me.data.value?.validUntil;
  return date && Date.parse(date) - Date.now() <= 14 * 86400000
    ? new Intl.DateTimeFormat(locale.value, { dateStyle: "long" }).format(
        new Date(date),
      )
    : undefined;
});
const paused = computed(
  () =>
    enabled.value &&
    status.data.value?.state === "paused" &&
    ["key_invalid", "key_forbidden", "scope_revoked"].includes(
      status.data.value.reason ?? "",
    ),
);
</script>
<template>
  <aside
    v-if="paused || expiring"
    class="dashboard-card retention-band"
    role="status"
  >
    <p v-if="paused">{{ t("retention.paused") }}</p>
    <p v-if="expiring">{{ t("retention.expiring", { date: expiring }) }}</p>
    <RouterLink class="plain-button" to="/app/schluessel">{{
      t("retention.replace")
    }}</RouterLink>
  </aside>
</template>
