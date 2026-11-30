<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import AppShell from "../components/app/AppShell.vue";
import {
  getTariffs,
  saveTariffs,
  ApiError,
  type Installation,
  type Tariffs,
} from "../api/client";
import { today } from "../history/period";
import { parsePrice, localMidnight } from "../money/input";
const props = defineProps<{
  installation: Installation;
  name: string;
  authorized: boolean;
}>();
const { t, locale } = useI18n();
const route = useRoute(),
  router = useRouter();
interface Row {
  start: string;
  end: string;
  imported: string;
  exported: string;
  error: string;
  original?: Tariffs["tariffs"][number];
}
const rows = ref<Row[]>([]),
  busy = ref(false),
  loaded = ref(false),
  error = ref("");
const controller = new AbortController();
const localDate = (date: string) =>
  new Intl.DateTimeFormat("sv-SE", { timeZone: "Europe/Berlin" }).format(
    new Date(date),
  );
const back = computed(() =>
  route.query.from === "jetzt" ? "/app/jetzt#month" : "/app/geld",
);
onMounted(async () => {
  if (!props.authorized) return;
  try {
    const data = await getTariffs(props.installation.id, controller.signal);
    rows.value = data.tariffs.map((r) => ({
      original: r,
      start: localDate(r.start),
      end: r.end ? localDate(r.end) : "",
      imported:
        r.importRate?.value.replace(".", locale.value === "de" ? "," : ".") ??
        "",
      exported:
        r.exportRate?.value.replace(".", locale.value === "de" ? "," : ".") ??
        "",
      error: "",
    }));
    if (!rows.value.length)
      rows.value.push({
        start: today(),
        end: "",
        imported: "",
        exported: "",
        error: "",
      });
    loaded.value = true;
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  }
});
function readPrice(row: Row, kind: "imported" | "exported") {
  const original =
    kind === "imported"
      ? row.original?.importRate?.value
      : row.original?.exportRate?.value;
  return original !== undefined && row[kind].replace(",", ".") === original
    ? original
    : parsePrice(row[kind]);
}
function add() {
  rows.value.push({
    start: "",
    end: "",
    imported: "",
    exported: "",
    error: "",
  });
}
async function save() {
  if (busy.value) return;
  error.value = "";
  const tariffs = rows.value.map((row) => {
    const imported = readPrice(row, "imported"),
      exported = readPrice(row, "exported"),
      start =
        row.original && row.start === localDate(row.original.start)
          ? row.original.start
          : localMidnight(row.start),
      end =
        row.original?.end && row.end === localDate(row.original.end)
          ? row.original.end
          : row.end
            ? localMidnight(row.end)
            : null;
    row.error =
      imported === null ||
      exported === null ||
      !start ||
      (row.end && !end) ||
      (end && start && end <= start)
        ? t("money.invalid")
        : "";
    return {
      start: start ?? "",
      end: end ?? null,
      ...(imported
        ? { importRate: { value: imported, unit: "ct/kWh" as const } }
        : {}),
      ...(exported
        ? { exportRate: { value: exported, unit: "ct/kWh" as const } }
        : {}),
    };
  });
  if (rows.value.some((r) => r.error)) return;
  const sorted = [...tariffs].sort((a, b) => a.start.localeCompare(b.start));
  if (
    sorted.some(
      (r, i) => i > 0 && (!sorted[i - 1]?.end || sorted[i - 1]!.end! > r.start),
    )
  ) {
    error.value = t("money.overlap");
    return;
  }
  busy.value = true;
  try {
    await saveTariffs(
      props.installation.id,
      { timezone: "Europe/Berlin", tariffs },
      controller.signal,
    );
    await router.replace({
      path: back.value.split("#")[0],
      hash: back.value.includes("#") ? "#month" : "",
      state: { installationId: props.installation.id, tariffsSaved: true },
    });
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
  <AppShell
    :selected-id="installation.id"
    :enabled="['jetzt', 'verlauf', 'geld', 'mehr']"
  >
    <div class="money-page">
      <h1>{{ t("money.prices") }}</h1>
      <p v-if="!authorized">{{ t("money.noContinuity") }}</p>
      <form v-else-if="loaded" class="tariff-form" @submit.prevent="save">
        <fieldset
          v-for="(row, index) in rows"
          :key="index"
          class="dashboard-card"
        >
          <legend v-if="rows.length > 1">
            {{ t("money.period") }} {{ index + 1 }}
          </legend>
          <template
            v-for="kind in ['imported', 'exported'] as const"
            :key="kind"
          >
            <label :for="`${kind}-${index}`">{{
              t(
                kind === "imported"
                  ? "money.importQuestion"
                  : "money.exportQuestion",
              )
            }}</label>
            <p class="small" :id="`${kind}-help-${index}`">
              {{
                t(kind === "imported" ? "money.importHelp" : "money.exportHelp")
              }}
            </p>
            <div class="price-input">
              <input
                :id="`${kind}-${index}`"
                v-model="row[kind]"
                type="text"
                inputmode="decimal"
                :placeholder="t('money.pricePlaceholder')"
                :aria-describedby="`${kind}-help-${index} ${kind}-read-${index}`"
                :aria-invalid="!!row.error"
              /><span>{{ t("money.unit") }}</span>
            </div>
            <p :id="`${kind}-read-${index}`" class="small" role="status">
              {{
                readPrice(row, kind)
                  ? t("money.recognized", {
                      price: readPrice(row, kind)?.replace(
                        ".",
                        locale === "de" ? "," : ".",
                      ),
                    })
                  : t("money.unknown")
              }}
            </p>
          </template>
          <details :open="index > 0">
            <summary>{{ t("money.periods") }} · {{ row.start }}</summary>
            <p class="small">{{ t("money.dateHelp") }}</p>
            <label :for="`start-${index}`">{{ t("money.valid") }}</label><input
              :id="`start-${index}`"
              v-model="row.start"
              type="date"
              min="2000-01-01"
              max="9999-12-31"
            />
            <label :for="`end-${index}`">{{ t("money.end") }}</label><input
              :id="`end-${index}`"
              v-model="row.end"
              type="date"
              min="2000-01-01"
              max="9999-12-31"
            />
            <p v-if="!row.end" class="small">{{ t("money.until") }}</p>
            <button
              v-if="rows.length > 1"
              type="button"
              class="plain-button"
              @click="rows.splice(index, 1)"
            >
              {{ t("money.remove") }}
            </button>
          </details>
          <p v-if="row.error" role="alert" class="form-error">
            {{ row.error }}
          </p>
        </fieldset>
        <details>
          <summary>{{ t("money.add") }}</summary>
          <button type="button" class="plain-button" @click="add">
            {{ t("money.add") }}
          </button>
        </details>
        <p class="small">{{ t("money.note") }}</p>
        <p v-if="error" role="alert" class="form-error">{{ error }}</p>
        <div class="money-actions">
          <button class="plain-button primary" type="submit" :disabled="busy">
            {{ t("money.save") }}</button><RouterLink
            class="plain-button"
            :to="back"
            >{{ t("money.cancel") }}</RouterLink
          >
        </div>
      </form>
      <p v-else-if="error" role="alert">{{ error }}</p>
      <p v-else-if="authorized" role="status">{{ t("ui.loading") }}</p>
    </div>
  </AppShell>
</template>
