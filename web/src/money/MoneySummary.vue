<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import {
  getTariffs,
  getHistoryKpis,
  getDefinitions,
  ApiError,
  type Kpis,
  type KpiDefinition,
} from "../api/client";
import { formatEuro } from "./format";
import Value from "../components/app/Value.vue";
import Explainer from "../components/app/Explainer.vue";
import { today } from "../history/period";
const props = withDefaults(
  defineProps<{
    id: string;
    authorized: boolean;
    compact?: boolean;
    period?: "month" | "year";
    date?: string;
  }>(),
  { period: "month", date: undefined },
);
const { t, locale } = useI18n();
const data = ref<Kpis>(),
  energy = ref<Kpis>(),
  definitions = ref<KpiDefinition[]>([]),
  hasPrices = ref(false),
  loaded = ref(false),
  error = ref("");
const controller = new AbortController();
const date = computed(() => props.date ?? today());
const money = (value: unknown) =>
  typeof value === "string"
    ? formatEuro(value, locale.value)
    : t("money.unavailable");
function amount(result: Kpis["results"][number]["result"] | undefined) {
  const formatted = money(result?.value);
  return result?.quality === "partial" && result.value !== null
    ? t("money.minimum", { amount: formatted })
    : formatted;
}
const timestamp = (value: string) =>
  new Intl.DateTimeFormat(locale.value, {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "Europe/Berlin",
  }).format(new Date(value));
const definition = (id: string) =>
  definitions.value.find((d) => d.id === id)?.explanations[
    locale.value === "en" ? "en" : "de"
  ];
const maxAmount = computed(() =>
  Math.max(
    1,
    ...(data.value?.money?.months.flatMap((m) =>
      m.results.map((r) =>
        typeof r.result.value === "string"
          ? Math.abs(Number(r.result.value))
          : 0,
      ),
    ) ?? []),
  ),
);
onMounted(async () => {
  if (!props.authorized) {
    loaded.value = true;
    return;
  }
  try {
    const prices = await getTariffs(props.id, controller.signal);
    hasPrices.value = prices.tariffs.some((r) => r.importRate || r.exportRate);
    if (hasPrices.value) {
      data.value = await getHistoryKpis(
        props.id,
        props.period,
        date.value,
        ["G01", "G02"],
        controller.signal,
      );
      if (!props.compact)
        definitions.value = await getDefinitions(controller.signal);
    } else if (!props.compact) {
      energy.value = await getHistoryKpis(
        props.id,
        props.period,
        date.value,
        ["E03", "E04"],
        controller.signal,
      );
    }
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  } finally {
    loaded.value = true;
  }
});
onUnmounted(() => {
  controller.abort();
  data.value = undefined;
});
</script>
<template>
  <div class="money-summary">
    <p v-if="!loaded" role="status">{{ t("ui.loading") }}</p>
    <p v-else-if="error" role="alert">{{ error }}</p>
    <template v-else-if="!hasPrices">
      <p v-for="entry in energy?.results" :key="entry.id">
        {{
          t(entry.id === "E03" ? "live.fromGrid" : "live.channel.grid_export")
        }}:
        <Value
          :value="
            typeof entry.result.value === 'number' ? entry.result.value : null
          "
          :status="entry.result.quality"
          unit="kWh"
          description=""
        />
      </p>
      <p>{{ authorized ? t("money.invite") : t("money.noContinuity") }}</p>
      <RouterLink
        v-if="authorized"
        class="plain-button"
        :to="{
          path: '/app/strompreise',
          query: { from: compact ? 'jetzt' : 'geld' },
          state: { installationId: id },
        }"
        >{{ t("money.enter") }}</RouterLink
      >
    </template>
    <template v-else-if="data">
      <p v-for="id in ['G02', 'G01']" :key="id" class="money-headline">
        {{ t(id === "G01" ? "money.imported" : "money.exported") }}:
        <strong>{{
          amount(data.results.find((r) => r.id === id)?.result)
        }}</strong>
      </p>
      <p
        v-if="data.results.some((r) => r.result.quality !== 'complete')"
        class="small"
      >
        {{ t("money.missing") }}
      </p>
      <p class="small">{{ t("money.note") }}</p>
      <RouterLink
        v-if="compact"
        class="plain-button"
        :to="{ path: '/app/geld', state: { installationId: id } }"
        >{{ t("money.title") }}</RouterLink
      >
      <template v-else>
        <Explainer
          :title="t('money.explain')"
          :explanation="{
            definition: t('money.blocked'),
            calculation: definition('G01')?.calculation ?? t('money.note'),
            period:
              timestamp(data.window.start) + ' – ' + timestamp(data.window.end),
            timeZone: data.window.timezone,
            dataAsOf: timestamp(data.window.dataAsOf),
            version: data.results
              .map((r) => r.id + ' ' + r.definitionVersion)
              .join(', '),
            completeness: data.results.every(
              (r) => r.result.quality === 'complete',
            )
              ? t('past.complete')
              : t('money.missing'),
          }"
        />
        <section v-if="data.money?.rows.length" class="dashboard-card">
          <h2>{{ t("money.calculation") }}</h2>
          <article
            v-for="(row, index) in data.money.rows"
            :key="index"
            class="money-row"
          >
            <h3>
              {{
                t(row.kind === "import" ? "money.imported" : "money.exported")
              }}
            </h3>
            <p class="small">
              {{ timestamp(row.start) }} – {{ timestamp(row.end) }}
            </p>
            <p>
              {{
                typeof row.energy.result.value === "number"
                  ? new Intl.NumberFormat(locale, {
                      maximumFractionDigits: 3,
                    }).format(row.energy.result.value)
                  : t("ui.noReading")
              }}
              kWh ×
              {{ row.rate.replace(".", locale === "de" ? "," : ".") }} ct/kWh =
              {{ amount(row.amount.result) }}
            </p>
          </article>
        </section>
        <section
          v-if="data.money?.months.length"
          class="dashboard-card money-months"
        >
          <h2>{{ t("money.months") }}</h2>
          <article v-for="month in data.money.months" :key="month.start">
            <h3>
              {{
                new Intl.DateTimeFormat(locale, {
                  month: "long",
                  year: "numeric",
                  timeZone: "Europe/Berlin",
                }).format(new Date(month.start))
              }}
            </h3>
            <div
              v-for="result in month.results"
              :key="result.id"
              class="euro-bar-row"
            >
              <span
                >{{
                  t(result.id === "G01" ? "money.imported" : "money.exported")
                }}: {{ amount(result.result) }}</span
              >
              <div class="euro-bar-track" aria-hidden="true">
                <div
                  class="euro-bar"
                  :class="{ export: result.id === 'G02' }"
                  :style="{
                    width:
                      (typeof result.result.value === 'string'
                        ? (Math.abs(Number(result.result.value)) / maxAmount) *
                          100
                        : 0) + '%',
                  }"
                />
              </div>
            </div>
          </article>
        </section>
        <details v-if="data.results.some((r) => r.omittedIntervals?.length)">
          <summary>{{ t("money.gaps") }}</summary>
          <ul v-for="result in data.results" :key="result.id">
            <li v-for="gap in result.omittedIntervals" :key="gap.start">
              {{ timestamp(gap.start) }} – {{ timestamp(gap.end) }}:
              {{ t("money." + gap.reason) }}
            </li>
          </ul>
        </details>
      </template>
    </template>
  </div>
</template>
