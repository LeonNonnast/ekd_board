<script setup lang="ts">
import { computed, ref, useId } from "vue";
import { useI18n } from "vue-i18n";
import type { Series } from "../api/client";
import Value from "../components/app/Value.vue";
const props = defineProps<{ series: Series }>();
const { t, locale } = useI18n();
const id = useId();
const pattern = id.replaceAll(":", "") + "-gaps";
const position = (stamp: string) =>
  ((Date.parse(stamp) - Date.parse(props.series.window.start)) /
    (Date.parse(props.series.window.end) -
      Date.parse(props.series.window.start))) *
  360;
const index = ref(0);
const points = computed(
  () => props.series.series.find((s) => s.channel === "pv")?.points ?? [],
);
const current = computed(
  () => points.value[Math.min(index.value, points.value.length - 1)],
);
// Geometry only. Energy and quality are supplied by the server, never summed here.
const maximum = computed(() =>
  Math.max(1, ...points.value.map((p) => p.measurement.value ?? 0)),
);
const time = (stamp: string) =>
  new Intl.DateTimeFormat(locale.value, {
    hour: "2-digit",
    minute: "2-digit",
    timeZone: "Europe/Berlin",
  }).format(new Date(stamp));
const label = computed(() =>
  current.value
    ? `${time(current.value.start)} – ${time(current.value.end)}`
    : t("ui.noReading"),
);
</script>
<template>
  <div v-if="points.length" class="day-timeline">
    <svg viewBox="0 0 360 70" role="img" :aria-label="t('live.solarTimeline')">
      <defs>
        <pattern
          :id="pattern"
          width="6"
          height="6"
          patternUnits="userSpaceOnUse"
        >
          <path d="M0 6 6 0" class="gap-pattern" />
        </pattern>
      </defs>
      <rect
        class="gap-background"
        x="0"
        y="0"
        width="360"
        height="65"
        :style="{ fill: `url(#${pattern})` }"
      />
      <rect
        v-for="point in points.filter((p) => p.measurement.value !== null)"
        :key="point.start + '-background'"
        class="interval-background"
        :x="position(point.start)"
        y="0"
        :width="position(point.end) - position(point.start)"
        height="65"
      />
      <rect
        v-for="(point, i) in points"
        :key="point.start"
        :x="position(point.start)"
        :y="
          point.measurement.value === null
            ? 0
            : 65 - (point.measurement.value / maximum) * 60
        "
        :width="Math.max(1, position(point.end) - position(point.start) - 1)"
        :height="
          point.measurement.value === null
            ? 65
            : Math.max(1, (point.measurement.value / maximum) * 60)
        "
        :class="{
          missing: point.measurement.value === null,
          selected: i === Number(index),
        }"
      />
    </svg>
    <label :for="id">{{ t("live.interval") }}</label><input
      :id="id"
      v-model.number="index"
      type="range"
      min="0"
      :max="points.length - 1"
      step="1"
      :aria-valuetext="label"
    />
    <p>
      {{ label }} ·
      <Value
        :value="current?.measurement.value ?? null"
        :status="current?.measurement.quality ?? 'unavailable'"
        unit="Wh"
        description=""
      />
    </p>
  </div>
</template>
