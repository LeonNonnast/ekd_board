<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  init,
  use,
  type EChartsCoreOption,
  type EChartsType,
} from "echarts/core";
import { LineChart, BarChart } from "echarts/charts";
import {
  GridComponent,
  AriaComponent,
  MarkAreaComponent,
  DataZoomComponent,
} from "echarts/components";
import { SVGRenderer } from "echarts/renderers";
import type { Series } from "../api/client";
import type { Period } from "./period";
import Value from "../components/app/Value.vue";
use([
  LineChart,
  BarChart,
  GridComponent,
  AriaComponent,
  MarkAreaComponent,
  DataZoomComponent,
  SVGRenderer,
]);
const role = (channel: string) =>
  channel === "pv"
    ? "solar"
    : channel === "total_load"
      ? "consumption"
      : channel.startsWith("battery")
        ? "battery"
        : "grid";
const symbol = (channel: string) =>
  ({
    solar: "circle",
    consumption: "rect",
    battery: "triangle",
    grid: "diamond",
  })[role(channel)];
const dash = (channel: string) =>
  ({
    solar: "solid",
    consumption: [12, 4, 2, 4],
    battery: [8, 4],
    grid: [2, 4],
  })[role(channel)];
const props = defineProps<{
  series: Series;
  comparison?: Series;
  period: Period;
}>();
const { t, locale } = useI18n();
const channelName = (channel: string) =>
  channel === "total_load" ? t("past.consumed") : t(`live.channel.${channel}`);
const host = ref<HTMLDivElement>();
const table = ref(false);
const selected = ref(["pv", "total_load"]);
const index = ref(0);
const tablePage = ref(0);
let chart: EChartsType | undefined;
let resize: ResizeObserver | undefined;
const motion = matchMedia("(prefers-reduced-motion: reduce)");
const theme = matchMedia("(prefers-color-scheme: dark)");
const entries = computed(() =>
  props.series.series.filter((s) =>
    s.points.some((p) => p.measurement.value !== null),
  ),
);
const active = computed(() =>
  entries.value.filter((s) => selected.value.includes(s.channel)),
);
const points = computed(() =>
  [
    ...new Map(
      active.value.flatMap((s) => s.points.map((p) => [p.start, p] as const)),
    ).values(),
  ].sort((a, b) => a.start.localeCompare(b.start)),
);
const current = computed(
  () => points.value[Math.min(index.value, points.value.length - 1)],
);
const rows = computed(() =>
  [props.series, ...(props.comparison ? [props.comparison] : [])].flatMap(
    (data, i) =>
      data.series
        .filter((s) => selected.value.includes(s.channel))
        .flatMap((s) =>
          s.points.map((p) => ({
            ...p,
            channel: s.channel,
            comparison: i === 1,
          })),
        ),
  ),
);
const pageRows = computed(() =>
  rows.value.slice(tablePage.value * 48, (tablePage.value + 1) * 48),
);
function stamp(value: string) {
  return new Intl.DateTimeFormat(locale.value, {
    timeZone: props.series.window.timezone,
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZoneName: "shortOffset",
  }).format(new Date(value));
}
function draw() {
  if (!host.value || !chart) return;
  const style = getComputedStyle(host.value);
  const color = (channel: string) =>
    style.getPropertyValue("--app-" + role(channel)).trim();
  const start = Date.parse(props.series.window.start),
    end = Date.parse(props.series.window.end);
  // Chart geometry only; values and quality remain the server's native intervals.
  const ranges: [number, number][] = [];
  for (const entry of active.value) {
    let cursor = start;
    for (const p of entry.points) {
      const a = Date.parse(p.start),
        b = Date.parse(p.end);
      if (a > cursor) ranges.push([cursor, a]);
      if (p.measurement.value === null) ranges.push([a, b]);
      cursor = Math.max(cursor, b);
    }
    if (cursor < end) ranges.push([cursor, end]);
  }
  const option: EChartsCoreOption = {
    animation: !motion.matches,
    aria: {
      enabled: true,
      description: t("past.chartDescription"),
      decal: { show: true },
    },
    textStyle: { color: style.getPropertyValue("--app-text").trim() },
    grid: { left: 52, right: 12, top: 24, bottom: 76 },
    xAxis: {
      type: "time",
      min: start,
      max: end,
      axisLabel: {
        hideOverlap: true,
        formatter: (v: number) =>
          new Intl.DateTimeFormat(locale.value, {
            timeZone: props.series.window.timezone,
            ...(props.period === "day"
              ? { hour: "2-digit" }
              : { day: "numeric", month: "short" }),
          }).format(v),
      },
    },
    yAxis: {
      type: "value",
      name: "kWh",
      axisLabel: {
        formatter: (v: number) =>
          new Intl.NumberFormat(locale.value).format(v / 1000),
      },
    },
    dataZoom: [
      { type: "inside", zoomOnMouseWheel: false },
      {
        type: "slider",
        height: 48,
        handleSize: 48,
        moveHandleSize: 0,
        bottom: 8,
      },
    ],
    series: [
      ...active.value.map((s, i) => ({
        name: channelName(s.channel),
        type: props.period === "day" ? "line" : "bar",
        connectNulls: false,
        symbol: symbol(s.channel),
        showSymbol: false,
        itemStyle: {
          color: color(s.channel),
          decal: {
            symbol: symbol(s.channel),
            dashArrayX: [1, 4],
            dashArrayY: [2, 6],
          },
        },
        lineStyle: {
          color: color(s.channel),
          type: dash(s.channel),
        },
        data: s.points.flatMap((p, index) => {
          const previous = s.points[index - 1];
          const gap =
            previous && previous.end < p.start
              ? [[Date.parse(previous.end), null]]
              : [];
          return [...gap, [Date.parse(p.start), p.measurement.value]];
        }),
        markArea:
          i === 0
            ? {
                silent: true,
                itemStyle: {
                  color: "transparent",
                  decal: {
                    symbol: "rect",
                    dashArrayX: [1, 0],
                    dashArrayY: [2, 4],
                    rotation: -Math.PI / 4,
                    color: style.getPropertyValue("--app-muted").trim(),
                  },
                },
                data: ranges.map(([a, b]) => [{ xAxis: a }, { xAxis: b }]),
              }
            : undefined,
      })),
      ...(props.comparison?.series
        .filter((s) => selected.value.includes(s.channel))
        .map((s) => {
          const window = props.comparison!.window,
            a = Date.parse(window.start),
            duration = Date.parse(window.end) - a;
          return {
            name: t("past.comparison") + " " + channelName(s.channel),
            type: "line",
            connectNulls: false,
            showSymbol: false,
            lineStyle: { type: "dashed", width: 2 },
            itemStyle: { color: color(s.channel) },
            data: s.points.map((p) => [
              start + ((Date.parse(p.start) - a) / duration) * (end - start),
              p.measurement.value,
            ]),
          };
        }) ?? []),
    ],
  };
  chart.setOption(option, true);
}
watch(
  () => [
    props.series,
    props.comparison,
    props.period,
    locale.value,
    selected.value,
  ],
  () => {
    index.value = 0;
    tablePage.value = 0;
    draw();
  },
  { deep: true },
);
onMounted(() => {
  chart = init(host.value!, undefined, { renderer: "svg" });
  chart.on("click", (event) => {
    if (Array.isArray(event.data) && typeof event.data[0] === "number") {
      const stamp = event.data[0];
      const at = points.value.findIndex((p) => Date.parse(p.start) === stamp);
      if (at >= 0) index.value = at;
    }
  });
  resize = new ResizeObserver(() => chart?.resize());
  resize.observe(host.value!);
  motion.addEventListener("change", draw);
  theme.addEventListener("change", draw);
  draw();
});
onUnmounted(() => {
  resize?.disconnect();
  chart?.dispose();
  motion.removeEventListener("change", draw);
  theme.removeEventListener("change", draw);
});
</script>
<template>
  <div class="history-chart">
    <fieldset class="history-legend">
      <legend>{{ t("past.series") }}</legend>
      <label v-for="entry in entries" :key="entry.channel"><input v-model="selected" type="checkbox" :value="entry.channel" /><svg
        class="history-swatch"
        viewBox="0 0 48 16"
        aria-hidden="true"
        :style="{ color: `var(--app-${role(entry.channel)})` }"
      >
        <path
          d="M0 8H48"
          fill="none"
          stroke="currentColor"
          stroke-width="3"
          :stroke-dasharray="
            role(entry.channel) === 'solar'
              ? '0'
              : role(entry.channel) === 'consumption'
                ? '12 4 2 4'
                : role(entry.channel) === 'battery'
                  ? '8 4'
                  : '2 4'
          "
        /></svg>{{ channelName(entry.channel) }}</label>
    </fieldset>
    <div
      ref="host"
      class="history-plot"
      role="img"
      :aria-label="t('past.chartDescription')"
    />
    <p class="history-gap-key">
      <span aria-hidden="true" />{{ t("past.gap") }}
    </p>
    <p v-if="comparison">┄ {{ t("past.comparison") }}</p>
    <template v-if="current">
      <label class="small" for="history-point">{{ t("live.interval") }}</label>
      <input
        id="history-point"
        v-model.number="index"
        class="history-slider"
        type="range"
        min="0"
        :max="points.length - 1"
      />
      <p>{{ stamp(current.start) }} – {{ stamp(current.end) }}</p>
      <p v-for="s in active" :key="s.channel">
        {{ channelName(s.channel) }}:
        <Value
          :value="
            s.points.find((p) => p.start === current?.start)?.measurement
              .value ?? null
          "
          :status="
            s.points.find((p) => p.start === current?.start)?.measurement
              .quality ?? 'unavailable'
          "
          unit="Wh"
          description=""
        />
      </p>
    </template>
    <button class="plain-button" :aria-expanded="table" @click="table = !table">
      {{ t(table ? "past.hideTable" : "past.asTable") }}
    </button>
    <div v-if="table" class="history-table">
      <table>
        <caption>
          {{
            t("past.nativeIntervals")
          }}
        </caption>
        <thead>
          <tr>
            <th scope="col">{{ t("past.interval") }}</th>
            <th scope="col">{{ t("past.reading") }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="row in pageRows"
            :key="row.start + row.channel + row.comparison"
          >
            <th scope="row">
              {{ row.comparison ? t("past.comparison") + ": " : ""
              }}{{ stamp(row.start) }} – {{ stamp(row.end) }}<br />{{
                channelName(row.channel)
              }}
            </th>
            <td>
              <Value
                :value="row.measurement.value"
                :status="row.measurement.quality"
                unit="Wh"
                description=""
              />
            </td>
          </tr>
        </tbody>
      </table>
      <div class="history-actions">
        <button
          class="plain-button"
          :disabled="tablePage === 0"
          @click="tablePage--"
        >
          {{ t("past.previous") }}
        </button><span>{{ tablePage + 1 }} /
          {{ Math.max(1, Math.ceil(rows.length / 48)) }}</span><button
          class="plain-button"
          :disabled="(tablePage + 1) * 48 >= rows.length"
          @click="tablePage++"
        >
          {{ t("past.next") }}
        </button>
      </div>
    </div>
  </div>
</template>
