<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { formatValue, type Unit } from "./format";
const props = defineProps<{
  value: number | null;
  status: "complete" | "partial" | "unavailable" | "invalid";
  unit: Unit;
  description: string;
}>();
const { t, locale } = useI18n();
const available = computed(
  () =>
    props.value !== null &&
    Number.isFinite(props.value) &&
    (props.status === "complete" || props.status === "partial"),
);
</script>
<template>
  <span class="app-value">
    <template v-if="available"><template v-if="status === 'partial'"><span aria-hidden="true">◐ </span>{{ t("ui.atLeast") + " " }}</template>{{ formatValue(value!, unit, locale) }} {{ description }}</template>
    <template v-else><span aria-hidden="true">– </span>{{ t("ui.noReading") }}</template>
  </span>
</template>
