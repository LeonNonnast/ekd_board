<script setup lang="ts">
import { ref, computed, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import {
  getDefinitions,
  getHistoryKpis,
  ApiError,
  type Kpis,
  type KpiDefinition,
} from "../api/client";
import { useRetention } from "./state";
import { today, shift } from "../history/period";
const props = defineProps<{ id: string }>();
const { t, locale } = useI18n();
const { enabled } = useRetention();
const busy = ref(false),
  error = ref(""),
  data = ref<Kpis>(),
  definition = ref<KpiDefinition>();
const controller = new AbortController();
const month = shift(today().slice(0, 7) + "-01", "month", -1);
const observed = computed(() => {
  const v = data.value?.results[0]?.result.value;
  return v &&
    typeof v === "object" &&
    "min" in v &&
    "max" in v &&
    typeof v.min === "number" &&
    typeof v.max === "number"
    ? v
    : undefined;
});
async function load() {
  if (busy.value || document.hidden || !enabled.value) return;
  busy.value = true;
  error.value = "";
  try {
    const definitions = await getDefinitions(controller.signal);
    const d = definitions.find(
      (d) => d.id === "O01" && d.status === "candidate",
    );
    if (!d) return;
    definition.value = d;
    data.value = await getHistoryKpis(
      props.id,
      "month",
      month,
      [d.id],
      controller.signal,
    );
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
  <details
    v-if="enabled"
    @toggle="($event.target as HTMLDetailsElement).open && !data && load()"
  >
    <summary>{{ t("retention.pattern") }}</summary>
    <p>
      {{
        new Intl.DateTimeFormat(locale, {
          month: "long",
          year: "numeric",
        }).format(new Date(month + "T12:00:00Z"))
      }}
    </p>
    <p v-if="busy" role="status">{{ t("ui.loading") }}</p>
    <p v-if="observed">
      {{ t("retention.observed", { from: observed.min, to: observed.max }) }}
    </p>
    <p v-else-if="!busy && !error">{{ t("retention.noPattern") }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <details v-if="definition">
      <summary>{{ t("ui.explain") }}</summary>
      <p>
        {{
          definition.explanations?.[locale === "en" ? "en" : "de"]
            ?.calculation ?? definition.explanation.calculation
        }}
      </p>
      <p v-if="data">
        {{ t("ui.version") + ": " + data.results[0]?.definitionVersion }}
        · {{ data.window.start }} – {{ data.window.end }}<br />{{
          t("ui.dataAsOf")
        }}: {{ data.window.dataAsOf }}
      </p>
    </details>
  </details>
</template>
