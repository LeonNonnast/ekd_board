<script setup lang="ts">
import RetentionOffer from "../retention/Offer.vue";
import RetentionBands from "../retention/Bands.vue";
import { computed, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import AppShell from "../components/app/AppShell.vue";
import Explainer from "../components/app/Explainer.vue";
import Value from "../components/app/Value.vue";
import ErrorCard from "../components/app/ErrorCard.vue";
import BatteryObservation from "../live/BatteryObservation.vue";
import HistoryChart from "../history/HistoryChart.vue";
import {
  anchor,
  periods,
  shift,
  today,
  validDate,
  type Period,
} from "../history/period";
import {
  ApiError,
  getHistory,
  getDefinitions,
  getHistoryKpis,
  type Installation,
  type Series,
  type KpiDefinition,
  type Kpis,
} from "../api/client";
import type { components } from "../api/gen/schema";
import { conclusionText } from "../live/conclusion";
const props = defineProps<{
  installation: Installation;
  name: string;
  authorized: boolean;
}>();
const { t, locale } = useI18n();
const route = useRoute(),
  router = useRouter(),
  cache = useQueryClient();
const period = computed<Period>(() =>
  periods.includes(route.query.period as Period)
    ? (route.query.period as Period)
    : "day",
);
const date = computed(() =>
  anchor(
    validDate(route.query.date) && route.query.date <= today()
      ? route.query.date
      : today(),
    period.value,
  ),
);
const comparisonMode = ref("");
const data = ref<Series>(),
  comparison = ref<Series>(),
  definitions = ref<KpiDefinition[]>([]),
  details = ref<Kpis>();
const busy = ref(false),
  comparing = ref(false),
  detailBusy = ref(false),
  error = ref<ApiError>(),
  detailError = ref<ApiError>();
const showDetails = ref(false);
const calendar = ref<HTMLDialogElement>(),
  calendarTrigger = ref<HTMLButtonElement>();
const calendarMonth = ref(today().slice(0, 7) + "-01");
let controller = new AbortController(),
  detailController = new AbortController();
let ended = false,
  generation = 0,
  touchX = 0;
let ignoreSwipe = false;
let lastDay: string | undefined;
let searchDate = today();
const searched = ref(false);
async function latestDay() {
  if (lastDay === today()) {
    await navigate(lastDay, "day");
    return;
  }
  busy.value = true;
  error.value = undefined;
  const signal = controller.signal;
  try {
    for (let attempt = 0; attempt < 7; attempt++) {
      const candidate = searchDate;
      if (candidate === lastDay) {
        await navigate(candidate, "day");
        return;
      }
      const result = await getHistory(
        props.installation.id,
        "day",
        candidate,
        channels.value,
        signal,
      );
      if (signal.aborted) return;
      searchDate = shift(candidate, "day", -1);
      if (
        result.series.some((s) =>
          s.points.some((p) => p.measurement.value !== null),
        )
      ) {
        lastDay = candidate;
        await navigate(candidate, "day");
        return;
      }
    }
    searched.value = true;
  } catch (e) {
    if (!signal.aborted) await handle(e);
  } finally {
    if (!signal.aborted) busy.value = false;
  }
}
// Inventory does not currently declare channels. Ask for the contracted native
// energy channels; absent channels stay unknown and never produce cards.
const channels = computed<components["schemas"]["Channel"][]>(() => [
  "pv",
  "total_load",
  "grid_import",
  "grid_export",
  "battery_charge",
  "battery_discharge",
  "wallbox",
  "heat_pump",
  "heating_rod",
]);
const empty = computed(
  () =>
    data.value &&
    !data.value.series.some((s) =>
      s.points.some((p) => p.measurement.value !== null),
    ),
);
const cards = computed(
  () =>
    data.value?.series.filter(
      (s) => s.total?.value !== null && s.total?.value !== undefined,
    ) ?? [],
);
const sentence = computed(() =>
  conclusionText(data.value?.conclusion, locale.value, t),
);
const comparisonSentence = computed(() =>
  conclusionText(comparison.value?.conclusion, locale.value, t),
);
const compareGaps = computed(() =>
  comparison.value?.series.some(
    (s) =>
      data.value?.series.some(
        (main) =>
          main.channel === s.channel &&
          main.points.some((p) => p.measurement.value !== null),
      ) && s.total?.quality !== "complete",
  ),
);
const title = computed(() => label(date.value, period.value));
const next = computed(() => shift(date.value, period.value, 1));
function label(date: string, period: Period) {
  const options: Intl.DateTimeFormatOptions =
    period === "year"
      ? { year: "numeric" }
      : period === "month"
        ? { month: "long", year: "numeric" }
        : { day: "numeric", month: "long", year: "numeric" };
  const format = (d: string) =>
    new Intl.DateTimeFormat(locale.value, {
      ...options,
      timeZone: "UTC",
    }).format(new Date(d + "T12:00:00Z"));
  return period === "week"
    ? `${format(date)} – ${format(shift(date, "day", 6))}`
    : format(date);
}
const calendarDays = computed(() => {
  const from = new Date(calendarMonth.value + "T12:00:00Z"),
    month = from.getUTCMonth();
  const days: string[] = [];
  while (from.getUTCMonth() === month) {
    days.push(from.toISOString().slice(0, 10));
    from.setUTCDate(from.getUTCDate() + 1);
  }
  return days;
});
async function navigate(d: string, p = period.value) {
  calendar.value?.close();
  await router.replace({
    path: route.path,
    query: { period: p, date: anchor(d, p) },
    state: { installationId: props.installation.id },
  });
}
function openCalendar() {
  calendarMonth.value = date.value.slice(0, 7) + "-01";
  calendar.value?.showModal();
}
function startSwipe(e: TouchEvent) {
  touchX = e.touches[0]?.clientX ?? 0;
  ignoreSwipe =
    e.target instanceof Element &&
    e.target.closest('.history-chart, input[type="range"], .history-plot') !==
      null;
}
function swipe(e: TouchEvent) {
  if (ignoreSwipe) return;
  const delta = (e.changedTouches[0]?.clientX ?? touchX) - touchX;
  if (Math.abs(delta) > 80) {
    const d = shift(date.value, period.value, delta > 0 ? -1 : 1);
    if (d <= today()) void navigate(d);
  }
}
async function handle(e: unknown, target = error) {
  if (ended || controller.signal.aborted) return;
  if (e instanceof ApiError) {
    if (
      e.state.action === "login" ||
      [
        "not_found",
        "scope_revoked",
        "key_invalid",
        "key_expired",
        "key_forbidden",
      ].includes(e.code)
    ) {
      data.value = undefined;
      comparison.value = undefined;
      details.value = undefined;
      cache.clear();
      await router.replace("/app/anmelden?reason=expired");
    } else target.value = e;
  }
}
async function load() {
  const own = ++generation;
  controller.abort();
  detailController.abort();
  detailController = new AbortController();
  controller = new AbortController();
  data.value = undefined;
  comparison.value = undefined;
  details.value = undefined;
  error.value = undefined;
  detailError.value = undefined;
  showDetails.value = false;
  busy.value = true;
  comparing.value = false;
  detailBusy.value = false;
  const signal = controller.signal;
  try {
    const result = await getHistory(
      props.installation.id,
      period.value,
      date.value,
      channels.value,
      signal,
    );
    if (signal.aborted || own !== generation) return;
    data.value = result;
    if (
      period.value === "day" &&
      result.series.some((s) =>
        s.points.some((p) => p.measurement.value !== null),
      )
    )
      lastDay = !lastDay || date.value > lastDay ? date.value : lastDay;
    if (!definitions.value.length) {
      const catalog = await getDefinitions(signal);
      if (signal.aborted || own !== generation) return;
      definitions.value = catalog;
    }
    busy.value = false;
    if (comparisonMode.value) await loadComparison();
  } catch (e) {
    if (!signal.aborted) await handle(e);
  } finally {
    if (own === generation) busy.value = false;
  }
}
async function loadComparison() {
  comparison.value = undefined;
  if (!comparisonMode.value || !data.value || busy.value || comparing.value)
    return;
  comparing.value = true;
  const own = generation,
    mode = comparisonMode.value,
    signal = controller.signal;
  try {
    const result = await getHistory(
      props.installation.id,
      period.value,
      shift(date.value, period.value, -1, mode === "year"),
      channels.value,
      signal,
    );
    if (!signal.aborted && own === generation && mode === comparisonMode.value)
      comparison.value = result;
  } catch (e) {
    if (!signal.aborted) await handle(e);
  } finally {
    if (own === generation) comparing.value = false;
  }
}
async function loadDetails() {
  if (
    !showDetails.value ||
    details.value ||
    detailBusy.value ||
    busy.value ||
    comparing.value
  )
    return;
  detailBusy.value = true;
  detailError.value = undefined;
  const own = generation,
    signal = detailController.signal;
  try {
    const ids = definitions.value
      .filter(
        (d) =>
          d.status === "candidate" &&
          d.unit !== "EUR" &&
          !data.value?.series.some((s) => s.definitionId === d.id) &&
          d.requiredChannels.every(
            (c) =>
              c === "battery_soc" ||
              data.value?.series.some(
                (s) =>
                  s.channel === c &&
                  s.points.some((p) => p.measurement.value !== null),
              ),
          ),
      )
      .map((d) => d.id);
    if (ids.length) {
      const result = await getHistoryKpis(
        props.installation.id,
        period.value,
        date.value,
        ids,
        signal,
      );
      if (!signal.aborted && own === generation) details.value = result;
    }
  } catch (e) {
    if (!signal.aborted) await handle(e, detailError);
  } finally {
    if (own === generation) detailBusy.value = false;
  }
}
const detailItems = computed(
  () =>
    details.value?.results.filter(
      (r) => r.result.value !== null && typeof r.result.value !== "string",
    ) ?? [],
);
function explanation(
  id: string,
  version: string,
  hash: string,
  quality: string,
  window = data.value?.window,
) {
  const d = definitions.value.find((d) => d.id === id),
    text = d?.explanations[locale.value === "en" ? "en" : "de"];
  return {
    definition: text?.meaning ?? t("ui.noReading"),
    calculation: text?.calculation ?? t("ui.noReading"),
    period: window
      ? new Intl.DateTimeFormat(locale.value, {
          dateStyle: "medium",
          timeStyle: "short",
          timeZone: window.timezone,
        }).formatRange(new Date(window.start), new Date(window.end))
      : title.value,
    timeZone: window?.timezone ?? props.installation.timezone,
    dataAsOf: window
      ? new Intl.DateTimeFormat(locale.value, {
          dateStyle: "medium",
          timeStyle: "short",
          timeZone: window.timezone,
        }).format(new Date(window.dataAsOf))
      : "",
    version: `${version} · ${hash}`,
    completeness: `${t(quality === "complete" ? "past.complete" : "past.incomplete")} ${text?.limitations ?? ""}`,
  };
}
const deviceZone = computed(
  () =>
    Intl.DateTimeFormat().resolvedOptions().timeZone !==
    props.installation.timezone,
);
function group(channel: string) {
  return channel.startsWith("battery")
    ? "battery"
    : ["wallbox", "heat_pump", "heating_rod"].includes(channel)
      ? "devices"
      : "energy";
}
watch(
  () => route.query,
  () => {
    if (
      route.query.period !== period.value ||
      route.query.date !== date.value ||
      Object.keys(route.query).length !== 2
    ) {
      void navigate(date.value, period.value);
      return;
    }
    void load();
  },
  { immediate: true },
);
watch(
  () => [busy.value, comparing.value],
  () => {
    if (!busy.value && !comparing.value && showDetails.value)
      void loadDetails();
  },
);
watch(comparisonMode, () => {
  void loadComparison();
});
onUnmounted(() => {
  ended = true;
  generation++;
  controller.abort();
  detailController.abort();
  data.value = undefined;
  comparison.value = undefined;
  details.value = undefined;
  definitions.value = [];
});
</script>
<template>
  <AppShell
    :enabled="['jetzt', 'verlauf', 'geld', 'mehr']"
    :selected-id="installation.id"
    @reconnect="load"
  >
    <section
      class="history-page"
      @touchstart.passive="startSwipe"
      @touchend.passive="swipe"
    >
      <RetentionBands v-if="authorized" />
      <h1>
        {{ t("ui.nav.verlauf") }} <span class="small">{{ name }}</span>
      </h1>
      <RetentionOffer
        v-if="authorized && (period !== 'day' || comparisonMode)"
        context="history"
      />
      <div class="history-periods" role="group" :aria-label="t('past.period')">
        <button
          v-for="p in periods"
          :key="p"
          class="plain-button"
          :aria-pressed="period === p"
          @click="navigate(date, p)"
        >
          {{ t(`past.${p}`) }}
        </button>
      </div>
      <div class="history-switch">
        <button
          class="icon-button"
          :aria-label="t('past.previous')"
          :disabled="date <= '2000-01-01'"
          @click="navigate(shift(date, period, -1))"
        >
          ‹</button
        ><button
          ref="calendarTrigger"
          class="plain-button"
          aria-haspopup="dialog"
          @click="openCalendar"
        >
          {{ title }}</button
        ><button
          class="icon-button"
          :aria-label="t('past.next')"
          :disabled="next > today()"
          @click="navigate(next)"
        >
          ›
        </button>
      </div>
      <p v-if="deviceZone" class="small">{{ installation.timezone }}</p>
      <p v-if="busy" role="status">{{ t("auth.progress") }}</p>
      <ErrorCard v-if="error" :error="error" @action="load" />
      <template v-if="data">
        <div v-if="empty" class="dashboard-card">
          <p>{{ t("past.empty") }}</p>
          <button class="plain-button" :disabled="busy" @click="latestDay">
            {{ t(searched ? "past.searchMore" : "past.lastDay") }}
          </button>
        </div>
        <template v-else>
          <p class="history-conclusion">
            {{ sentence || t("history.unavailable") }}
          </p>
          <label class="history-compare"
            >{{ t("past.compare")
            }}<select
              v-model="comparisonMode"
              :disabled="busy || comparing || detailBusy"
            >
              <option value="">{{ t("past.without") }}</option>
              <option value="previous">{{ t("past.prior") }}</option>
              <option value="year">{{ t("past.priorYear") }}</option>
            </select></label
          >
          <p v-if="comparing" role="status">
            {{ t("past.loadingComparison") }}
          </p>
          <p v-if="comparison">
            {{ t("past.comparison") }}:
            {{ comparisonSentence || t("history.unavailable") }}
          </p>
          <p v-if="compareGaps">{{ t("past.compareGaps") }}</p>
          <HistoryChart
            :series="data"
            :comparison="comparison"
            :period="period"
          />
          <section
            v-for="category in ['energy', 'battery', 'devices']"
            :key="category"
          >
            <h2 v-if="cards.some((c) => group(c.channel) === category)">
              {{ t(`past.${category}`) }}
            </h2>
            <div class="history-cards">
              <article
                v-for="entry in cards.filter(
                  (c) => group(c.channel) === category,
                )"
                :key="entry.channel"
                class="dashboard-card"
              >
                <div class="history-card-heading">
                  <h3>
                    {{
                      entry.channel === "total_load"
                        ? t("past.consumed")
                        : t(`live.channel.${entry.channel}`)
                    }}
                  </h3>
                  <Explainer
                    v-if="definitions.some((d) => d.id === entry.definitionId)"
                    :title="t(`live.channel.${entry.channel}`)"
                    :explanation="
                      explanation(
                        entry.definitionId!,
                        entry.definitionVersion!,
                        entry.definitionHash!,
                        entry.total!.quality,
                      )
                    "
                  />
                </div>
                <Value
                  :value="entry.total!.value"
                  :status="entry.total!.quality"
                  unit="Wh"
                  description=""
                />
              </article>
            </div>
          </section>
          <BatteryObservation
            v-if="
              cards.some(
                (c) =>
                  c.channel === 'battery_charge' ||
                  c.channel === 'battery_discharge',
              )
            "
            :id="installation.id"
          />
          <details
            @toggle="
              showDetails = ($event.target as HTMLDetailsElement).open;
              loadDetails();
            "
          >
            <summary>{{ t("past.details") }}</summary>
            <p v-if="detailBusy" role="status">{{ t("auth.progress") }}</p>
            <ErrorCard
              v-if="detailError"
              :error="detailError"
              @action="loadDetails"
            />
            <p v-if="details && !detailItems.length">{{ t("ui.noReading") }}</p>
            <div class="history-cards">
              <article
                v-for="item in detailItems"
                :key="item.id"
                class="dashboard-card"
              >
                <div class="history-card-heading">
                  <h3>
                    {{
                      definitions.find((d) => d.id === item.id)?.explanations[
                        locale === "en" ? "en" : "de"
                      ].name
                    }}
                  </h3>
                  <Explainer
                    :explanation="
                      explanation(
                        item.id,
                        item.definitionVersion,
                        item.definitionHash,
                        item.result.quality,
                        details?.window,
                      )
                    "
                  />
                </div>
                <p>
                  <template v-if="item.result.quality === 'partial'">
                    {{ t("ui.atLeast") }} </template>{{
                    typeof item.result.value === "number"
                      ? new Intl.NumberFormat(locale, {
                          maximumFractionDigits: 1,
                        }).format(item.result.value)
                      : typeof item.result.value === "object" &&
                          item.result.value
                        ? `${new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(item.result.value.min)} – ${new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(item.result.value.max)}`
                        : t("ui.noReading")
                  }}
                  {{ item.result.unit }}
                </p>
              </article>
            </div>
          </details>
        </template>
      </template>
      <!-- P7 may supply an explicitly authorized retention offer here. -->
      <slot name="retention-offer" />
    </section>
    <dialog
      ref="calendar"
      class="help-sheet history-calendar"
      aria-labelledby="calendar-title"
      @close="calendarTrigger?.focus()"
    >
      <div class="sheet-header">
        <h2 id="calendar-title">{{ t("past.choose") }}</h2>
        <button class="plain-button" autofocus @click="calendar?.close()">
          {{ t("auth.close") }}
        </button>
      </div>
      <div class="sheet-content">
        <div class="history-switch">
          <button
            class="icon-button"
            :aria-label="t('past.previous')"
            :disabled="calendarMonth <= '2000-01-01'"
            @click="calendarMonth = shift(calendarMonth, 'month', -1)"
          >
            ‹
          </button>
          <p>{{ label(calendarMonth, "month") }}</p>
          <button
            class="icon-button"
            :aria-label="t('past.next')"
            :disabled="shift(calendarMonth, 'month', 1) > today()"
            @click="calendarMonth = shift(calendarMonth, 'month', 1)"
          >
            ›
          </button>
        </div>
        <div class="history-calendar-days">
          <button
            v-for="d in calendarDays"
            :key="d"
            class="plain-button"
            :disabled="d > today()"
            :aria-label="label(d, 'day')"
            @click="navigate(d)"
          >
            {{ Number(d.slice(-2)) }}
          </button>
        </div>
      </div>
    </dialog>
  </AppShell>
</template>
