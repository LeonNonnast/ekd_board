<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import AppShell from "../components/app/AppShell.vue";
import Value from "../components/app/Value.vue";
import type { Status } from "../components/app/status";
import {
  ApiError,
  getToday,
  getMe,
  getPreferences,
  savePreferences,
  refreshLive,
  type Installation,
  type Preferences,
  type Series,
} from "../api/client";
import { LiveStream, type Snapshot, type LiveEvent } from "../live/stream";
import { conclusionText } from "../live/conclusion";
import DayTimeline from "../live/DayTimeline.vue";
import MoneySummary from "../money/MoneySummary.vue";
import Flow from "../live/Flow.vue";
const props = defineProps<{
  installation: Installation;
  name: string;
  authorized: boolean;
  multiple: boolean;
  demo?: { snapshot: Snapshot; series: Series };
}>();
const { t, locale } = useI18n();
const router = useRouter();
const monthCard = ref<HTMLElement>();
const tariffsSaved = !!window.history.state.tariffsSaved;
const cache = useQueryClient();
const snapshot = ref<Snapshot>();
const series = ref<Series>();
const deviceSeries = ref<Series>();
let requestedDevices = false;
const preferences = ref<Preferences>();
const preferenceBusy = ref(false);
const preferenceError = ref<ApiError>();
const todayLoading = ref(true);
const todayError = ref(false);
const visible = (card: string) =>
  preferences.value?.homeLayout.find((item) => item.cardId === card)
    ?.visible !== false;
async function updatePreferences(value: Preferences) {
  if (props.demo) {
    preferences.value = value;
    return;
  }
  preferenceBusy.value = true;
  preferenceError.value = undefined;
  try {
    const result = await savePreferences(
      { ...value, language: locale.value === "en" ? "en" : "de" },
      controller.signal,
    );
    if (!ended) preferences.value = result;
  } catch (error) {
    await handle(error);
    if (error instanceof ApiError) preferenceError.value = error;
  } finally {
    preferenceBusy.value = false;
  }
}
function changeMode(event: Event) {
  if (!preferences.value) return;
  const displayMode = (event.target as HTMLSelectElement)
    .value as Preferences["displayMode"];
  void updatePreferences({ ...preferences.value, displayMode });
}
function toggleCard(cardId: string, event: Event) {
  if (!preferences.value) return;
  const homeLayout = preferences.value.homeLayout.filter(
    (item) => item.cardId !== cardId,
  );
  homeLayout.push({
    cardId,
    visible: (event.target as HTMLInputElement).checked,
  });
  void updatePreferences({ ...preferences.value, homeLayout });
}
const status = ref("");
const retryAt = ref<string>();
const now = ref(Date.now());
const offline = ref(!navigator.onLine);
const list = ref(false);
const busy = ref(false);
const detail = ref<HTMLDialogElement>();
const detailTrigger = ref<HTMLButtonElement>();
const closeButton = ref<HTMLButtonElement>();
const controller = new AbortController();
let dayController = new AbortController();
let stream: LiveStream | undefined;
let timer: ReturnType<typeof setInterval> | undefined;
let ended = false;
const age = computed(() =>
  snapshot.value?.fetchedAt
    ? Math.max(
        0,
        Math.floor((now.value - Date.parse(snapshot.value.fetchedAt)) / 60000),
      )
    : undefined,
);
const absolute = computed(() =>
  snapshot.value?.fetchedAt
    ? new Intl.DateTimeFormat(locale.value, {
        dateStyle: "medium",
        timeStyle: "short",
        timeZone: "Europe/Berlin",
      }).format(new Date(snapshot.value.fetchedAt))
    : t("ui.noReading"),
);
const active = computed<Status[]>(() =>
  props.demo
    ? []
    : status.value === "provider_unavailable"
      ? ["provider"]
      : status.value === "throttled"
        ? ["limited"]
        : status.value === "stale" ||
            (snapshot.value?.fetchedAt !== null &&
              snapshot.value?.fetchedAt !== undefined &&
              now.value - Date.parse(snapshot.value.fetchedAt) > 15 * 60 * 1000)
          ? ["stale"]
          : [],
);
const battery = computed(() =>
  snapshot.value?.readings.find(
    (r) => r.channel === "battery_soc" && r.value !== null,
  ),
);
const devices = computed(
  () =>
    snapshot.value?.readings.filter(
      (r) =>
        ["wallbox", "heat_pump", "heating_rod"].includes(r.channel) &&
        snapshot.value?.availableChannels.includes(r.channel),
    ) ?? [],
);
const hasToday = computed(() =>
  series.value?.series.some(
    (s) => s.total?.value !== null && s.total?.value !== undefined,
  ),
);
const intervalRows = computed(() =>
  [
    ...new Map(
      series.value?.series.flatMap((s) =>
        s.points.map((p) => [p.start + p.end, p] as const),
      ) ?? [],
    ).values(),
  ].sort((a, b) => a.start.localeCompare(b.start)),
);
const todayConclusion = computed(() =>
  conclusionText(series.value?.conclusion, locale.value, t),
);
const todayGrid = computed(
  () => series.value?.series.find((s) => s.channel === "grid_import")?.total,
);
const todayPv = computed(
  () => series.value?.series.find((s) => s.channel === "pv")?.total,
);
const paused = computed(
  () => !!retryAt.value && Date.parse(retryAt.value) > now.value,
);
async function end() {
  ended = true;
  stream?.close();
  controller.abort();
  dayController.abort();
  snapshot.value = undefined;
  series.value = undefined;
  deviceSeries.value = undefined;
  preferences.value = undefined;
  cache.clear();
  await router.replace("/app/anmelden?reason=expired");
}
function accept(event: LiveEvent) {
  if (ended) return;
  if (event.type === "snapshot" || event.type === "update") {
    if (event.installationId !== props.installation.id) return;
    snapshot.value = event;
    if (!requestedDevices) {
      const channels = event.availableChannels.filter((c) =>
        ["wallbox", "heat_pump", "heating_rod"].includes(c),
      );
      if (channels.length) {
        requestedDevices = true;
        void getToday(props.installation.id, dayController.signal, channels)
          .then((value) => {
            if (!ended) deviceSeries.value = value;
          })
          .catch(handle);
      }
    }
    status.value = "";
    retryAt.value = undefined;
  } else if (event.type === "status") {
    status.value = event.status;
    retryAt.value = event.retryAt ?? undefined;
    if (["session_ended", "scope_revoked"].includes(event.status)) void end();
  }
}
async function handle(error: unknown) {
  if (
    error instanceof ApiError &&
    [
      "session_expired",
      "scope_revoked",
      "key_invalid",
      "key_forbidden",
    ].includes(error.code)
  )
    await end();
}
async function today() {
  try {
    const signal = dayController.signal;
    const result = await getToday(props.installation.id, signal);
    if (signal.aborted) return;
    if (!ended) {
      series.value = result;
      todayError.value = false;
    }
  } catch (error) {
    if (!dayController.signal.aborted) todayError.value = true;
    await handle(error);
  } finally {
    todayLoading.value = false;
  }
}
async function refresh() {
  if (busy.value || paused.value || document.hidden || !navigator.onLine)
    return;
  busy.value = true;
  try {
    accept(await refreshLive(props.installation.id, controller.signal));
    await today();
  } catch (error) {
    await handle(error);
    status.value = "provider_unavailable";
  } finally {
    busy.value = false;
  }
}
async function dismiss() {
  if (!preferences.value) return;
  try {
    preferences.value = await savePreferences(
      {
        ...preferences.value,
        language: locale.value === "en" ? "en" : "de",
        arrivalDismissed: true,
        dismissedHints: [
          ...new Set([
            ...(preferences.value.dismissedHints ?? []),
            "settings-storage",
          ]),
        ],
      },
      controller.signal,
    );
  } catch (error) {
    await handle(error);
  }
}
function visibility() {
  offline.value = !navigator.onLine;
  if (document.hidden || !navigator.onLine) {
    dayController.abort();
    requestedDevices = false;
    return;
  }
  if (dayController.signal.aborted) dayController = new AbortController();
  void today();
}
let returnedToMonth = false;
watch([snapshot, todayLoading, preferences, status], async () => {
  if (
    returnedToMonth ||
    window.location.hash !== "#month" ||
    todayLoading.value ||
    !preferences.value ||
    (!snapshot.value && !status.value)
  )
    return;
  returnedToMonth = true;
  // Wait for the cards above the target to settle before restoring its position.
  await nextTick();
  monthCard.value?.scrollIntoView({ block: "start" });
  monthCard.value?.focus({ preventScroll: true });
});
onMounted(() => {
  if (props.demo) {
    preferences.value = {
      displayMode: "simple",
      language: "de",
      theme: "system",
      homeLayout: [],
      arrivalDismissed: true,
    };
    return;
  }
  document.addEventListener("visibilitychange", visibility);
  window.addEventListener("offline", visibility);
  window.addEventListener("online", visibility);
  stream = new LiveStream(
    `/v1/installations/${encodeURIComponent(props.installation.id)}/live/events`,
    accept,
    (failures) => {
      if (!paused.value) status.value = "provider_unavailable";
      if (failures === 3) void getMe(controller.signal).catch(handle);
    },
  );
  if (!document.hidden && navigator.onLine) void today();
  if (props.authorized)
    void getPreferences(controller.signal)
      .then((p) => {
        if (!ended) preferences.value = p;
      })
      .catch(handle);
  timer = setInterval(() => {
    now.value = Date.now();
  }, 1000);
});
watch(
  () => props.demo,
  (value) => {
    if (value) {
      snapshot.value = value.snapshot;
      series.value = value.series;
      todayLoading.value = false;
    }
  },
  { immediate: true },
);
onUnmounted(() => {
  document.removeEventListener("visibilitychange", visibility);
  window.removeEventListener("offline", visibility);
  window.removeEventListener("online", visibility);
  dayController.abort();
  ended = true;
  controller.abort();
  stream?.close();
  clearInterval(timer);
  snapshot.value = undefined;
  series.value = undefined;
  deviceSeries.value = undefined;
  preferences.value = undefined;
});
</script>
<template>
  <AppShell
    :demo="!!demo"
    :selected-id="installation.id"
    :enabled="demo ? ['jetzt'] : ['jetzt', 'verlauf', 'geld', 'mehr']"
    :active="active"
    :retry-at="retryAt"
    @reconnect="stream?.reconnect()"
  >
    <template #primary-action
      ><RouterLink v-if="demo" class="plain-button" to="/app/anmelden">{{
        t("connect")
      }}</RouterLink
      ><template v-else
        ><button
          type="button"
          class="plain-button mobile-refresh"
          :disabled="busy || paused || offline"
          @click="refresh"
        >
          {{ t("live.refresh") }}
        </button></template
      ></template
    >
    <div class="dashboard">
      <div class="dashboard-heading">
        <h1>{{ name }}</h1>
        <RouterLink v-if="multiple" class="text-link" to="/app/anlagen">{{
          t("auth.changeSystem")
        }}</RouterLink>
      </div>
      <div v-if="!demo" class="live-age">
        <time
          :datetime="snapshot?.fetchedAt ?? undefined"
          :aria-label="t('live.retrieved') + ': ' + absolute"
          :title="absolute"
          >{{
            age === undefined
              ? t("live.waiting")
              : t("live.age", { minutes: age })
          }}</time><button
          type="button"
          class="plain-button desktop-refresh"
          :disabled="busy || paused || offline"
          @click="refresh"
        >
          {{ t("live.refresh") }}
        </button>
      </div>
      <h2 class="live-sentence">
        {{
          snapshot
            ? t(`live.category.${snapshot.flow.category}`)
            : t("ui.loading")
        }}
      </h2>
      <section
        v-if="hasToday"
        class="today-summary"
        :aria-label="t('live.today')"
      >
        <strong>{{ t("live.today") }} · </strong>
        <span v-if="todayConclusion">{{ todayConclusion }}</span>
        <Value
          v-else-if="todayPv"
          :value="todayPv.value"
          :status="todayPv.quality"
          unit="Wh"
          :description="t('live.generated')"
        />
        <span v-if="todayGrid && !todayConclusion">
          ·
          <Value
            :value="todayGrid.value"
            :status="todayGrid.quality"
            unit="Wh"
            :description="t('live.fromGrid')"
        /></span>
      </section>
      <p v-if="!hasToday && !todayLoading" class="small">
        {{ t(todayError ? "live.todayFailed" : "live.noToday") }}
      </p>
      <Flow v-if="snapshot" :snapshot="snapshot" :list="list" />
      <Flow
        v-if="snapshot && !list && preferences?.displayMode === 'detailed'"
        :snapshot="snapshot"
        list
      />
      <p v-if="!snapshot" role="status">{{ t("ui.loading") }}</p>
      <div class="flow-actions">
        <button class="plain-button" :aria-pressed="list" @click="list = !list">
          {{ t(list ? "live.showFlow" : "live.showList") }}</button><button
          ref="detailTrigger"
          class="plain-button"
          @click="detail?.showModal()"
        >
          {{ t("live.details") }}
        </button>
      </div>
      <aside
        v-if="
          !demo &&
          preferences &&
          (!preferences.arrivalDismissed ||
            !preferences.dismissedHints?.includes('settings-storage'))
        "
        class="arrival"
      >
        <p v-if="!preferences.arrivalDismissed">{{ t("live.arrival") }}</p>
        <p v-if="!preferences.dismissedHints?.includes('settings-storage')">
          {{ t("money.stored") }}
        </p>
        <button class="plain-button" @click="dismiss">
          {{ t("live.understood") }}
        </button>
      </aside>
      <section v-if="hasToday && visible('today')" class="dashboard-card">
        <h2>{{ t("live.today") }}</h2>
        <ul>
          <li v-for="entry in series?.series" :key="entry.channel">
            {{ t(`live.channel.${entry.channel}`) }}:
            <Value
              v-if="entry.total"
              :value="entry.total.value"
              :status="entry.total.quality"
              unit="Wh"
              description=""
            />
          </li>
        </ul>
        <DayTimeline v-if="series" :series="series" />
        <details :open="preferences?.displayMode === 'analysis'">
          <summary>{{ t("live.dayDetails") }}</summary>
          <div class="timeline">
            <table>
              <caption>
                {{
                  t("live.nativeIntervals")
                }}
              </caption>
              <thead>
                <tr>
                  <th>{{ t("live.from") }}</th>
                  <th v-for="entry in series?.series" :key="entry.channel">
                    {{ t(`live.channel.${entry.channel}`) }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="point in intervalRows" :key="point.start">
                  <th>
                    {{
                      new Intl.DateTimeFormat(locale, {
                        hour: "2-digit",
                        minute: "2-digit",
                        timeZone: "Europe/Berlin",
                      }).format(new Date(point.start))
                    }}
                  </th>
                  <td v-for="entry in series?.series" :key="entry.channel">
                    <Value
                      :value="
                        entry.points.find(
                          (p) => p.start === point.start && p.end === point.end,
                        )?.measurement.value ?? null
                      "
                      :status="
                        entry.points.find(
                          (p) => p.start === point.start && p.end === point.end,
                        )?.measurement.quality ?? 'unavailable'
                      "
                      unit="Wh"
                      description=""
                    />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </details>
      </section>
      <section v-if="battery && visible('battery')" class="dashboard-card">
        <h2>{{ t("live.battery") }}</h2>
        <p>
          <span aria-hidden="true">▰ </span
          ><Value
            :value="battery.value"
            :status="battery.quality"
            unit="%"
            :description="t('live.chargeLevel')"
          />
        </p>
      </section>
      <section
        v-if="devices.length && visible('devices')"
        class="dashboard-card"
      >
        <h2>{{ t("live.devices") }}</h2>
        <ul>
          <li v-for="device in devices" :key="device.channel">
            {{ t(`live.channel.${device.channel}`) }} ·
            {{
              device.value === null
                ? t("ui.noReading")
                : t(
                    device.value > 0
                      ? device.channel === "wallbox"
                        ? "live.charging"
                        : "live.running"
                      : "live.off",
                  )
            }}
            ·
            <Value
              :value="device.value"
              :status="device.quality"
              unit="W"
              description=""
            />
            <span class="device-energy"
              >{{ t("live.today") }}:
              <Value
                :value="
                  deviceSeries?.series.find((s) => s.channel === device.channel)
                    ?.total?.value ?? null
                "
                :status="
                  deviceSeries?.series.find((s) => s.channel === device.channel)
                    ?.total?.quality ?? 'unavailable'
                "
                unit="Wh"
                description=""
            /></span>
          </li>
        </ul>
      </section>
      <section
        v-if="!demo && authorized && visible('month')"
        id="month"
        ref="monthCard"
        tabindex="-1"
        class="dashboard-card"
      >
        <h2>{{ t("money.month") }}</h2>
        <p v-if="tariffsSaved" role="status">{{ t("money.saved") }}</p>
        <MoneySummary :id="installation.id" :authorized="authorized" compact />
      </section>
      <details
        v-if="preferences"
        id="layout"
        class="dashboard-card preferences"
        :open="$route.hash === '#layout'"
      >
        <summary>{{ t("live.customize") }}</summary>
        <p v-if="preferenceError" role="status">
          {{
            t(preferenceError.state.key, {
              minutes: Math.max(
                1,
                Math.ceil(preferenceError.retryAfterSeconds / 60),
              ),
            })
          }}
        </p>
        <label for="display-mode">{{ t("live.view") }}</label><select
          id="display-mode"
          :value="preferences.displayMode"
          :disabled="preferenceBusy"
          @change="changeMode"
        >
          <option value="simple">{{ t("live.simple") }}</option>
          <option value="detailed">{{ t("live.detailed") }}</option>
          <option value="analysis">{{ t("live.analysis") }}</option></select
        ><label
          v-for="card in ['today', 'battery', 'devices', 'month']"
          :key="card"
          class="card-choice"
          ><input
            type="checkbox"
            :checked="visible(card)"
            :disabled="preferenceBusy"
            @change="toggleCard(card, $event)"
          />{{ t(card === "month" ? "money.month" : `live.${card}`) }}</label
        >
      </details>
    </div>
    <dialog
      ref="detail"
      class="help-sheet flow-detail"
      aria-labelledby="flow-detail-title"
      @close="detailTrigger?.focus()"
      @keydown.tab.prevent="closeButton?.focus()"
    >
      <div class="sheet-header">
        <h2 id="flow-detail-title">{{ t("live.flow") }}</h2>
        <button
          ref="closeButton"
          class="plain-button"
          autofocus
          @click="detail?.close()"
        >
          {{ t("auth.close") }}
        </button>
      </div>
      <div class="sheet-content">
        <p>{{ t("live.arrows") }}</p>
        <Flow v-if="snapshot" :snapshot="snapshot" /><Flow
          v-if="snapshot"
          :snapshot="snapshot"
          list
        />
        <p>{{ t("live.retrieved") }}: {{ absolute }}</p>
      </div>
    </dialog>
  </AppShell>
</template>
