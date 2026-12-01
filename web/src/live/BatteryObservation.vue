<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  ApiError,
  getDefinitions,
  getHistoryKpis,
  type Kpis,
} from "../api/client";
import { shift, today } from "../history/period";
import Value from "../components/app/Value.vue";
import ErrorCard from "../components/app/ErrorCard.vue";
import { useRetention } from "../retention/state";
const { enabled: retentionEnabled } = useRetention();
const props = defineProps<{ id: string }>();
const { t, locale } = useI18n();
const data = ref<Kpis>(),
  busy = ref(false),
  error = ref<ApiError>();
const month = ref(shift(today().slice(0, 7) + "-01", "month", -1));
const controller = new AbortController();
const average = computed(() =>
  data.value?.results.find(
    (r) => r.id === "B04" && typeof r.result.value === "number",
  ),
);
const days = computed(() => data.value?.daily ?? []);
const title = computed(() =>
  new Intl.DateTimeFormat(locale.value, {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(month.value + "T12:00:00Z")),
);
const leadingDays = computed(
  () => (new Date(month.value + "T12:00:00Z").getUTCDay() + 6) % 7,
);
const weekdays = computed(() =>
  Array.from({ length: 7 }, (_, index) =>
    new Intl.DateTimeFormat(locale.value, {
      weekday: "short",
      timeZone: "UTC",
    }).format(new Date(Date.UTC(2026, 5, 1 + index))),
  ),
);
const dayLabel = (date: string) =>
  new Intl.DateTimeFormat(locale.value, {
    dateStyle: "medium",
    timeZone: "UTC",
  }).format(new Date(date + "T12:00:00Z"));
function range(value: unknown) {
  if (
    !value ||
    typeof value !== "object" ||
    !("min" in value) ||
    !("max" in value) ||
    typeof value.min !== "number" ||
    typeof value.max !== "number"
  )
    return t("ui.noReading");
  const f = new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 });
  return `${f.format(value.min)}–${f.format(value.max)} %`;
}
async function load() {
  if (busy.value || document.hidden) return;
  busy.value = true;
  error.value = undefined;
  data.value = undefined;
  try {
    const definitions = await getDefinitions(controller.signal);
    const ids = ["B05", "B04"].filter((id) =>
      definitions.some((d) => d.id === id && d.status === "candidate"),
    );
    if (!ids.includes("B05")) return;
    const result = await getHistoryKpis(
      props.id,
      "month",
      month.value,
      ids,
      controller.signal,
    );
    if (!controller.signal.aborted) data.value = result;
  } catch (e) {
    if (!controller.signal.aborted && e instanceof ApiError) error.value = e;
  } finally {
    busy.value = false;
  }
}
watch(month, () => void load());
onUnmounted(() => {
  controller.abort();
  data.value = undefined;
});
</script>
<template>
  <section class="dashboard-card battery-observation">
    <h2>{{ t("live.batteryFit") }}</h2>
    <details
      @toggle="($event.target as HTMLDetailsElement).open && !data && load()"
    >
      <summary>{{ t("batteryObservation.observe") }}</summary>
      <div v-if="retentionEnabled" class="retention-actions">
        <button
          class="plain-button"
          :disabled="
            busy || month <= shift(today().slice(0, 7) + '-01', 'month', -12)
          "
          @click="month = shift(month, 'month', -1)"
        >
          {{ t("retention.previousMonth") }}</button
        ><button
          class="plain-button"
          :disabled="
            busy || month >= shift(today().slice(0, 7) + '-01', 'month', -1)
          "
          @click="month = shift(month, 'month', 1)"
        >
          {{ t("retention.nextMonth") }}
        </button>
      </div>
      <p>{{ title }}</p>
      <p v-if="busy" role="status">{{ t("ui.loading") }}</p>
      <ErrorCard v-if="error" :error="error" @action="load" />
      <template v-if="data">
        <p>{{ t("batteryObservation.observed") }}</p>
        <p v-if="(data.completeDays ?? 0) < 7">
          {{ t("batteryObservation.week", { days: data.completeDays ?? 0 }) }}
        </p>
        <p v-else>
          {{ t("batteryObservation.days", { days: data.completeDays }) }}
        </p>
        <p v-if="average">
          <Value
            :value="
              typeof average.result.value === 'number'
                ? average.result.value
                : null
            "
            :status="average.result.quality"
            unit="%"
            :description="t('batteryObservation.average')"
          />
        </p>
        <p>{{ t("batteryObservation.limits") }}</p>
        <div class="battery-weekdays" aria-hidden="true">
          <span v-for="day in weekdays" :key="day">{{ day }}</span>
        </div>
        <div class="battery-calendar" role="list" :aria-label="title">
          <span
            v-for="n in leadingDays"
            :key="'blank-' + n"
            class="calendar-blank"
            aria-hidden="true"
          />
          <span
            v-for="day in days"
            :key="day.date"
            role="listitem"
            :aria-label="
              dayLabel(day.date) + ': ' + range(day.results[0]?.result.value)
            "
          >
            {{ Number(day.date.slice(-2)) }}
            <span aria-hidden="true">{{
              day.results[0]?.result.value != null ? "●" : "○"
            }}</span>
          </span>
        </div>
        <details>
          <summary>{{ t("batteryObservation.table") }}</summary>
          <div class="timeline">
            <table>
              <caption>
                {{
                  t("batteryObservation.observed")
                }}
                ·
                {{
                  title
                }}
              </caption>
              <thead>
                <tr>
                  <th>{{ t("live.from") }}</th>
                  <th>{{ t("live.chargeLevel") }}</th>
                  <th>{{ t("past.complete") }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="day in days" :key="day.date">
                  <th>{{ dayLabel(day.date) }}</th>
                  <td>{{ range(day.results[0]?.result.value) }}</td>
                  <td>
                    {{
                      t(
                        day.results[0]?.result.quality === "complete"
                          ? "past.complete"
                          : "past.incomplete",
                      )
                    }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </details>
      </template>
      <p v-if="!busy && !error && !data">{{ t("custom.noData") }}</p>
      <details>
        <summary>{{ t("batteryObservation.about") }}</summary>
        <p>{{ t("batteryObservation.observation") }}</p>
        <p>{{ t("batteryObservation.evidence") }}</p>
      </details>
      <slot name="retention-offer" />
    </details>
  </section>
</template>
