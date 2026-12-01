<script setup lang="ts">
import RetentionBands from "../retention/Bands.vue";
import { ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import { useQueryClient } from "@tanstack/vue-query";
import AppShell from "../components/app/AppShell.vue";
import {
  changeConsent,
  savePreferences,
  ApiError,
  type Installation,
} from "../api/client";
import { useRetention } from "../retention/state";
defineProps<{ installation: Installation }>();
const { t, locale } = useI18n(),
  cache = useQueryClient();
const { consent, status, preferences, enabled } = useRetention();
const accepted = ref(false),
  confirming = ref(false),
  erase = ref(true),
  busy = ref(false),
  error = ref(""),
  ended = ref(false);
const terms = computed(() => consent.data.value?.terms);
async function change(enable: boolean) {
  busy.value = true;
  error.value = "";
  try {
    await changeConsent(
      enable
        ? { enabled: true, terms: terms.value, deleteMeasurements: true }
        : { enabled: false, deleteMeasurements: erase.value },
    );
    accepted.value = false;
    confirming.value = false;
    ended.value = !enable;
    cache.removeQueries({
      predicate: (q) =>
        ![
          "me",
          "installations",
          "sync-consent",
          "sync-status",
          "retention-preferences",
        ].includes(String(q.queryKey[0])),
    });
    await Promise.all([consent.refetch(), status.refetch()]);
  } catch (e) {
    error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  } finally {
    busy.value = false;
  }
}
async function decline() {
  if (!preferences.data.value) return;
  busy.value = true;
  try {
    await savePreferences({
      ...preferences.data.value,
      offerDeclinedUntil: new Date(Date.now() + 90 * 86400000).toISOString(),
    });
    await preferences.refetch();
    window.location.assign("/app/jetzt");
  } catch {
    error.value = t("auth.unknown");
  } finally {
    busy.value = false;
  }
}
const date = (v: string) =>
  new Intl.DateTimeFormat(locale.value, { dateStyle: "long" }).format(
    new Date(v),
  );
</script>
<template>
  <AppShell
    :selected-id="installation.id"
    :enabled="['jetzt', 'verlauf', 'geld', 'mehr']"
    ><div class="money-page retention-page">
      <RetentionBands />
      <h1>{{ t("retention.title") }}</h1>
      <p v-if="consent.isPending.value" role="status">{{ t("ui.loading") }}</p>
      <p v-if="consent.isError.value || status.isError.value" role="alert">
        {{ t("auth.unknown") }}
      </p>
      <template v-if="terms"
        ><p v-if="ended" role="status">
          {{
            erase
              ? t("retention.deleted")
              : t("retention.ending", {
                  date: consent.data.value?.deletionDueAt
                    ? date(consent.data.value.deletionDueAt)
                    : "",
                })
          }}
        </p>
        <template v-if="!enabled"
          ><div class="retention-columns">
            <section class="dashboard-card">
              <h2>{{ t("retention.live") }}</h2>
              <p>{{ t("retention.before") }}</p>
            </section>
            <section class="dashboard-card">
              <h2>{{ t("retention.keep") }}</h2>
              <p>{{ t("retention.after") }}</p>
            </section>
          </div>
          <dl class="dashboard-card retention-terms">
            <dt>{{ t("retention.purpose") }}</dt>
            <dd>{{ terms.purpose }}</dd>
            <dt>{{ t("retention.what") }}</dt>
            <dd>{{ terms.storage }}</dd>
            <dt>{{ t("retention.frequency") }}</dt>
            <dd>
              {{
                t("retention.every", { minutes: terms.frequencySeconds / 60 })
              }}
            </dd>
            <dt>{{ t("retention.howlong") }}</dt>
            <dd>{{ terms.retention }}</dd>
            <dt>{{ t("retention.stop") }}</dt>
            <dd>{{ terms.revocation }}</dd>
          </dl>
          <p v-if="status.data.value?.estimatedRemainingSeconds != null">
            {{
              t("retention.plan", {
                hours: Math.ceil(
                  status.data.value.estimatedRemainingSeconds / 3600,
                ),
              })
            }}
          </p>
          <p v-else>{{ t("retention.estimateUnknown") }}</p>
          <form class="tariff-form" @submit.prevent="change(true)">
            <label class="retention-check"
              ><input v-model="accepted" type="checkbox" />{{
                t("retention.agree")
              }}</label
            >
            <div class="retention-actions">
              <button class="plain-button" :disabled="!accepted || busy">
                {{ t("retention.start") }}</button><button
                type="button"
                class="plain-button"
                :disabled="busy || !preferences.data.value"
                @click="decline"
              >
                {{ t("retention.declineFull") }}
              </button>
            </div>
          </form></template
        >
        <template v-else
          ><p role="status">
            {{ t("retention.state." + (status.data.value?.state ?? "queued")) }}
          </p>
          <p>{{ t("retention.close") }}</p>
          <ul>
            <li
              v-for="(item, index) in status.data.value?.installations"
              :key="item.installationId"
            >
              {{ t("auth.system", { number: index + 1 }) }}:
              {{
                t("retention.months", {
                  done: item.monthsCompleted,
                  pending: item.monthsPending,
                })
              }}
            </li>
          </ul>
          <p v-if="status.data.value?.estimatedRemainingSeconds != null">
            {{
              t("retention.estimate", {
                hours: Math.ceil(
                  status.data.value.estimatedRemainingSeconds / 3600,
                ),
              })
            }}
          </p>
          <p v-else>{{ t("retention.estimateUnknown") }}</p>
          <button
            v-if="!confirming"
            class="plain-button"
            @click="
              confirming = true;
              erase = true;
            "
          >
            {{ t("retention.end") }}
          </button>
          <form
            v-else
            class="dashboard-card tariff-form"
            @submit.prevent="change(false)"
          >
            <h2>{{ t("retention.end") }}</h2>
            <label class="retention-check"
              ><input v-model="erase" type="checkbox" />{{
                t("retention.erase")
              }}</label
            >
            <p>
              {{
                erase ? t("retention.eraseEffect") : t("retention.keepEffect")
              }}
            </p>
            <div class="retention-actions">
              <button class="plain-button" :disabled="busy">
                {{ t("retention.confirmEnd") }}</button><button
                type="button"
                class="plain-button"
                :disabled="busy"
                @click="confirming = false"
              >
                {{ t("retention.cancel") }}
              </button>
            </div>
          </form></template
        >
        <p>{{ t("retention.version", { version: terms.version }) }}</p>
        <RouterLink class="plain-button" to="/datenschutz">{{
          t("privacy")
        }}</RouterLink></template
      >
      <p v-if="error" role="alert">{{ error }}</p>
    </div></AppShell
  >
</template>
