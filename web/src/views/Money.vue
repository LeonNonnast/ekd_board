<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import AppShell from "../components/app/AppShell.vue";
import MoneySummary from "../money/MoneySummary.vue";
import type { Installation } from "../api/client";
import { today, shift, anchor } from "../history/period";
defineProps<{
  installation: Installation;
  name: string;
  authorized: boolean;
}>();
const { t } = useI18n();
const period = ref<"month" | "year">("month"),
  date = ref(today());
const saved = !!window.history.state.tariffsSaved;
</script>
<template>
  <AppShell
    :selected-id="installation.id"
    :enabled="['jetzt', 'verlauf', 'geld', 'mehr']"
    ><div class="money-page">
      <h1>{{ t("money.title") }}</h1>
      <p>{{ name }}</p>
      <p v-if="saved" role="status">{{ t("money.saved") }}</p>
      <div class="money-period">
        <label for="money-period">{{ t("past.period") }}</label><select
          id="money-period"
          v-model="period"
        >
          <option value="month">{{ t("past.month") }}</option>
          <option value="year">{{ t("past.year") }}</option></select
        ><button class="plain-button" @click="date = shift(date, period, -1)">
          {{ t("past.previous") }}</button
        ><time>{{
          anchor(date, period).slice(0, period === "year" ? 4 : 7)
        }}</time
        ><button
          class="plain-button"
          :disabled="anchor(date, period) >= anchor(today(), period)"
          @click="date = shift(date, period, 1)"
        >
          {{ t("past.next") }}
        </button>
      </div>
      <MoneySummary
        :key="installation.id + period + date"
        :id="installation.id"
        :authorized="authorized"
        :period="period"
        :date="date"
      />
      <RouterLink
        v-if="authorized"
        class="plain-button"
        :to="{
          path: '/app/strompreise',
          query: { from: 'geld' },
          state: { installationId: installation.id },
        }"
        >{{ t("money.prices") }}</RouterLink
      >
    </div></AppShell
  >
</template>
