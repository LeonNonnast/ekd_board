<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppShell from "../components/app/AppShell.vue";
import Value from "../components/app/Value.vue";
import Explainer from "../components/app/Explainer.vue";
import ErrorCard from "../components/app/ErrorCard.vue";
import Skeleton from "../components/app/Skeleton.vue";
import ThemeSelect, { type Theme } from "../components/app/ThemeSelect.vue";
import { ApiError } from "../api/client";
const { t } = useI18n();
const theme = ref<Theme>("auto");
const explanation = computed(() => ({
  definition: t("ui.definition"),
  calculation: t("ui.method"),
  period: "30.11.2026, 00:00–12:00",
  timeZone: "Europe/Berlin",
  dataAsOf: "30.11.2026, 12:00",
  version: "1",
  completeness: t("ui.partial"),
}));
</script>
<template>
  <AppShell :theme="theme" :enabled="['jetzt', 'verlauf', 'geld', 'mehr']">
    <template #help>
      <Explainer
        :title="t('ui.support')"
        :explanation="{ ...explanation, definition: t('ui.storage') }"
      />
    </template>
    <h1>{{ t("ui.story") }}</h1>
    <div class="app-actions"><ThemeSelect v-model="theme" /></div>
    <article
      v-for="status in [
        'complete',
        'partial',
        'unavailable',
        'invalid',
      ] as const"
      :key="status"
      class="app-card app-size-card"
    >
      <p>{{ t("ui.sample") }}</p>
      <Value
        :value="18.2"
        :status="status"
        unit="kWh"
        :description="t('ui.sample')"
      /><Explainer :explanation="explanation" />
    </article>
    <Skeleton />
    <ErrorCard
      :error="
        new ApiError(
          'provider_unavailable',
          0,
          '0123456789abcdef0123456789abcdef',
        )
      "
    />
  </AppShell>
</template>
