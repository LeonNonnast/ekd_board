<script setup lang="ts">
import { computed, useId } from "vue";
import { useI18n } from "vue-i18n";
import type { Snapshot } from "./stream";
import { formatValue } from "../components/app/format";
import Value from "../components/app/Value.vue";
const props = defineProps<{ snapshot: Snapshot; list?: boolean }>();
const { t, locale } = useI18n();
const marker = useId().replaceAll(":", "");
const points: Record<string, [number, number]> = {
  solar: [75, 35],
  house: [285, 35],
  grid: [75, 155],
  battery: [285, 155],
};
const channels = {
  solar: ["pv"],
  house: ["house"],
  grid: ["grid_import", "grid_export"],
  battery: ["battery_charge", "battery_discharge", "battery_soc"],
};
const nodes = computed(() =>
  Object.entries(channels).filter(
    ([id, cs]) =>
      id !== "battery" ||
      props.snapshot.readings.some(
        (r) => cs.includes(r.channel) && r.value !== null,
      ),
  ),
);
const devices = computed(() =>
  props.snapshot.readings.filter(
    (r) =>
      ["wallbox", "heat_pump", "heating_rod"].includes(r.channel) &&
      props.snapshot.availableChannels.includes(r.channel),
  ),
);
const nodeReading = (id: string) => {
  const readings = props.snapshot.readings.filter(
    (r) =>
      (channels[id as keyof typeof channels] as string[]).includes(r.channel) &&
      r.value !== null,
  );
  return (
    readings.find((r) => r.channel === "battery_soc") ??
    readings.find((r) => r.value! > 0) ??
    readings[0]
  );
};
</script>
<template>
  <div class="energy-flow">
    <svg
      v-if="!list"
      viewBox="0 0 360 200"
      role="img"
      :aria-label="t('live.flow')"
    >
      <defs>
        <marker
          :id="marker"
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="5"
          markerHeight="5"
          orient="auto-start-reverse"
        >
          <path d="M0 0 10 5 0 10Z" fill="currentColor" />
        </marker>
      </defs>
      <g
        v-for="(edge, index) in snapshot.flow.edges"
        :key="index"
        class="flow-edge"
      >
        <line
          v-if="points[edge.source] && points[edge.sink]"
          :x1="points[edge.source]![0]"
          :y1="points[edge.source]![1] + 18"
          :x2="points[edge.sink]![0]"
          :y2="points[edge.sink]![1] - 18"
          :stroke-width="Math.min(7, 1 + edge.watts / 1000)"
          :marker-end="`url(#${marker})`"
        />
        <text :x="180" :y="75 + index * 19" text-anchor="middle">
          {{ t(`live.${edge.source}`) }} → {{ t(`live.${edge.sink}`) }} ·
          {{
            new Intl.NumberFormat($i18n.locale, {
              maximumFractionDigits: 0,
            }).format(edge.watts)
          }}
          W
        </text>
      </g>
      <g v-for="[id] in nodes" :key="id">
        <rect
          :x="points[id]![0] - 65"
          :y="points[id]![1] - 27"
          width="130"
          height="54"
          rx="8"
        />
        <text :x="points[id]![0]" :y="points[id]![1] - 5" text-anchor="middle">
          {{
            id === "grid" && nodeReading(id)
              ? t(`live.channel.${nodeReading(id)!.channel}`)
              : t(`live.${id}`)
          }}
        </text>
        <text :x="points[id]![0]" :y="points[id]![1] + 15" text-anchor="middle">
          {{
            nodeReading(id)?.value === undefined
              ? t("ui.noReading")
              : formatValue(
                nodeReading(id)!.value!,
                nodeReading(id)!.unit === "%" ? "%" : "W",
                locale,
              )
          }}
        </text>
      </g>
    </svg>
    <ul v-else class="flow-list">
      <li
        v-for="reading in snapshot.readings.filter(
          (r) =>
            ['pv', 'house', 'grid_import', 'grid_export'].includes(r.channel) ||
            (r.value !== null &&
              !r.derived &&
              ['battery_charge', 'battery_discharge'].includes(r.channel)),
        )"
        :key="reading.channel"
      >
        {{ t(`live.channel.${reading.channel}`) }}:
        <Value
          :value="reading.value"
          :status="reading.quality"
          unit="W"
          description=""
        />
      </li>
      <li
        v-if="
          snapshot.readings.some(
            (r) =>
              r.derived &&
              ['battery_charge', 'battery_discharge'].includes(r.channel) &&
              r.value !== null,
          )
        "
      >
        {{ t("live.batteryDirectionUnknown") }}
      </li>
      <li v-for="(edge, index) in snapshot.flow.edges" :key="index">
        {{ t(`live.${edge.source}`) }} → {{ t(`live.${edge.sink}`) }}:
        {{ formatValue(edge.watts, "W", locale) }}
      </li>
    </ul>
    <ul
      v-if="devices.length"
      class="flow-devices"
      :aria-label="t('live.house')"
    >
      <li v-for="device in devices" :key="device.channel">
        {{ t(`live.channel.${device.channel}`) }} ·
        <Value
          :value="device.value"
          :status="device.quality"
          unit="W"
          description=""
        />
      </li>
    </ul>
    <p
      v-if="
        snapshot.flow.edges.length === 0 && snapshot.flow.category !== 'idle'
      "
      class="small"
    >
      {{ t("live.uncertain") }}
    </p>
  </div>
</template>
