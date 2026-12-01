<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { savePreferences } from "../api/client";
import { useRetention } from "./state";
const props = defineProps<{ context: "dashboard" | "history" }>();
const { t } = useI18n();
const { enabled, declined, preferences, consent } = useRetention();
const busy = ref(false),
  error = ref(false);
const visible = computed(
  () =>
    consent.isSuccess.value &&
    preferences.isSuccess.value &&
    !enabled.value &&
    !declined.value &&
    (props.context === "history" ||
      (preferences.data.value?.loginCount ?? 0) >= 2),
);
async function decline() {
  if (!preferences.data.value) return;
  busy.value = true;
  error.value = false;
  try {
    await savePreferences({
      ...preferences.data.value,
      offerDeclinedUntil: new Date(Date.now() + 90 * 86400000).toISOString(),
    });
    await preferences.refetch();
  } catch {
    error.value = true;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <aside v-if="visible" class="dashboard-card retention-offer">
    <h2>{{ t("retention.title") }}</h2>
    <p>{{ t("retention.offer") }}</p>
    <div class="retention-actions">
      <RouterLink class="plain-button" to="/app/aufbewahren">{{
        t("retention.details")
      }}</RouterLink><button
        class="plain-button"
        :disabled="busy"
        @click="decline"
      >
        {{ t("retention.decline") }}
      </button>
    </div>
    <p v-if="error" role="alert">{{ t("auth.unknown") }}</p>
  </aside>
</template>
