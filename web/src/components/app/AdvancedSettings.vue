<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import {
  ApiError,
  getDefinitions,
  getSettings,
  saveSettings,
  type Settings,
} from "../../api/client";
const props = defineProps<{ id: string; name: string }>();
const { t } = useI18n();
const controller = new AbortController();
const empty = ref<number>(),
  full = ref<number>(),
  start = ref(""),
  end = ref("");
const settings = ref<Settings>(),
  busy = ref(false),
  error = ref(""),
  saved = ref(false);
const defaults = ref<{
  empty: number;
  full: number;
  start: string;
  end: string;
}>();
const minutes = (clock: string) =>
  Number(clock.slice(0, 2)) * 60 + Number(clock.slice(3, 5));
function populate(value: Settings) {
  const d = defaults.value;
  if (!d) return;
  empty.value =
    value.thresholds.find((t) => t.id === "batteryEmptyPercent")?.value ??
    d.empty;
  full.value =
    value.thresholds.find((t) => t.id === "batteryFullPercent")?.value ??
    d.full;
  const clock = (id: string, fallback: string) => {
    const n = value.thresholds.find((t) => t.id === id)?.value;
    return n === undefined
      ? fallback
      : `${String(Math.floor(n / 60)).padStart(2, "0")}:${String(n % 60).padStart(2, "0")}`;
  };
  start.value = clock("nightStartMinute", d.start);
  end.value = clock("nightEndMinute", d.end);
}
onMounted(async () => {
  try {
    const definitions = await getDefinitions(controller.signal);
    const battery = definitions.find((d) => d.id === "B05")?.thresholds;
    const night = definitions.find((d) => d.id === "E08")?.thresholds;
    // Missing active definitions are not replaced with browser constants.
    if (!battery || !night) {
      error.value = t("custom.noData");
      return;
    }
    defaults.value = {
      empty: battery.batteryEmptyPercent,
      full: battery.batteryFullPercent,
      start: night.nightStart,
      end: night.nightEnd,
    };
    settings.value = await getSettings(props.id, controller.signal);
    populate(settings.value);
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  }
});
async function save(reset = false) {
  if (!settings.value || busy.value) return;
  if (
    !reset &&
    (empty.value === undefined ||
      full.value === undefined ||
      empty.value < 0 ||
      full.value > 100 ||
      empty.value >= full.value ||
      !/^\d{2}:\d{2}$/.test(start.value) ||
      !/^\d{2}:\d{2}$/.test(end.value) ||
      start.value === end.value)
  ) {
    error.value = t("advanced.invalid");
    return;
  }
  busy.value = true;
  error.value = "";
  saved.value = false;
  try {
    // Preserve a name changed elsewhere since this panel was opened.
    const current = await getSettings(props.id, controller.signal);
    const result = await saveSettings(
      props.id,
      {
        ...current,
        name: current.name || props.name,
        thresholds: reset
          ? []
          : [
              { id: "batteryEmptyPercent", value: empty.value!, unit: "%" },
              { id: "batteryFullPercent", value: full.value!, unit: "%" },
              {
                id: "nightStartMinute",
                value: minutes(start.value),
                unit: "min",
              },
              { id: "nightEndMinute", value: minutes(end.value), unit: "min" },
            ],
      },
      controller.signal,
    );
    if (!controller.signal.aborted) {
      settings.value = result;
      populate(result);
      saved.value = true;
    }
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  } finally {
    busy.value = false;
  }
}
onUnmounted(() => controller.abort());
</script>
<template>
  <form class="tariff-form" @submit.prevent="save()">
    <p>{{ t("advanced.explanation") }}</p>
    <template v-if="defaults && settings">
      <label for="battery-empty">{{ t("advanced.empty") }}</label><input
        id="battery-empty"
        v-model.number="empty"
        type="number"
        inputmode="decimal"
        min="0"
        max="100"
        step="any"
        required
      />
      <label for="battery-full">{{ t("advanced.full") }}</label><input
        id="battery-full"
        v-model.number="full"
        type="number"
        inputmode="decimal"
        min="0"
        max="100"
        step="any"
        required
      />
      <label for="night-start">{{ t("advanced.start") }}</label><input
        id="night-start"
        v-model="start"
        type="time"
        required
      />
      <label for="night-end">{{ t("advanced.end") }}</label><input
        id="night-end"
        v-model="end"
        type="time"
        required
      />
      <p>{{ t("advanced.defaults", defaults) }}</p>
      <button class="plain-button" :disabled="busy">
        {{ t("money.save") }}
      </button>
      <button
        type="button"
        class="plain-button"
        :disabled="busy"
        @click="save(true)"
      >
        {{ t("custom.reset") }}
      </button>
    </template>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="saved" role="status">{{ t("advanced.saved") }}</p>
  </form>
</template>
