<script setup lang="ts">
import MyData from "../components/app/MyData.vue";
import RetentionBands from "../retention/Bands.vue";
import { ref, onMounted, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import AdvancedSettings from "../components/app/AdvancedSettings.vue";
import AppShell from "../components/app/AppShell.vue";
import {
  ApiError,
  getMe,
  getSettings,
  saveSettings,
  getPreferences,
  savePreferences,
  logout,
  type Installation,
  type Preferences,
} from "../api/client";
import { useRetention } from "../retention/state";
const { enabled: retentionEnabled, status: retentionStatus } = useRetention();
const props = defineProps<{
  installation: Installation;
  name: string;
  authorized: boolean;
}>();
const { t, locale } = useI18n(),
  router = useRouter(),
  cache = useQueryClient();
const me = useQuery({
  queryKey: ["me"],
  queryFn: ({ signal }) => getMe(signal),
});
const settingsLoaded = ref(false);
const advancedOpen = ref(false);
const name = ref(props.name),
  error = ref(""),
  saved = ref(false),
  busy = ref(false),
  preferences = ref<Preferences>();
const controller = new AbortController();
onMounted(async () => {
  if (!props.authorized) return;
  try {
    const settings = await getSettings(
      props.installation.id,
      controller.signal,
    );
    name.value = settings.name || props.name;
    settingsLoaded.value = true;
    preferences.value = await getPreferences(controller.signal);
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  }
});
async function rename() {
  if (busy.value || !settingsLoaded.value) return;
  busy.value = true;
  error.value = "";
  saved.value = false;
  try {
    const settings = await getSettings(
      props.installation.id,
      controller.signal,
    );
    await saveSettings(
      props.installation.id,
      { ...settings, name: name.value },
      controller.signal,
    );
    await cache.invalidateQueries({ queryKey: ["installations"] });
    saved.value = true;
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  } finally {
    busy.value = false;
  }
}
async function appearance() {
  if (!preferences.value) return;
  busy.value = true;
  error.value = "";
  try {
    preferences.value = await savePreferences(
      { ...preferences.value, language: locale.value === "en" ? "en" : "de" },
      controller.signal,
    );
  } catch (e) {
    if (!controller.signal.aborted)
      error.value = e instanceof ApiError ? t(e.state.key) : t("auth.unknown");
  } finally {
    busy.value = false;
  }
}
async function signOut() {
  busy.value = true;
  error.value = "";
  try {
    const response = await logout();
    if (!response.ok) throw new Error();
    cache.clear();
    await router.replace("/app/anmelden");
  } catch {
    error.value = t("auth.unknown");
    busy.value = false;
  }
}
onUnmounted(() => controller.abort());
</script>
<template>
  <AppShell
    :selected-id="installation.id"
    :enabled="['jetzt', 'verlauf', 'geld', 'mehr']"
    :theme="preferences?.theme === 'system' ? 'auto' : preferences?.theme"
    ><div class="money-page">
      <RetentionBands v-if="authorized" />
      <h1>{{ t("money.more") }}</h1>
      <section class="dashboard-card">
        <h2>{{ t("advanced.installation") }} · {{ name }}</h2>
        <details v-if="authorized">
          <summary>{{ t("money.rename") }}</summary>
          <form class="tariff-form" @submit.prevent="rename">
            <label for="installation-name">{{ t("money.name") }}</label><input
              id="installation-name"
              :disabled="!settingsLoaded || busy"
              v-model="name"
              maxlength="200"
              required
            /><button class="plain-button" :disabled="busy || !settingsLoaded">
              {{ t("money.save") }}
            </button>
          </form>
        </details>
        <details
          v-if="authorized"
          @toggle="advancedOpen = ($event.target as HTMLDetailsElement).open"
        >
          <summary>{{ t("advanced.title") }}</summary>
          <AdvancedSettings
            v-if="advancedOpen"
            :id="installation.id"
            :name="name"
          />
        </details>
        <RouterLink class="plain-button" to="/app/anlagen">{{
          t("auth.changeSystem")
        }}</RouterLink>
      </section>
      <RouterLink
        v-if="authorized"
        class="plain-button"
        :to="{
          path: '/app/strompreise',
          query: { from: 'geld' },
          state: { installationId: installation.id },
        }"
        >{{ t("money.prices") }}</RouterLink
      >
      <div v-if="authorized" class="dashboard-card retention-links">
        <RouterLink class="plain-button" to="/app/aufbewahren">{{
          t("retention.title")
        }}</RouterLink>
        <p>
          {{
            t(
              "retention.state." +
                (retentionStatus.data.value?.state ?? "disabled"),
            )
          }}
        </p>
      </div>
      <div v-if="authorized" class="dashboard-card retention-links">
        <RouterLink class="plain-button" to="/app/schluessel">{{
          t("retention.myKey")
        }}</RouterLink>
        <p v-if="me.data.value?.validUntil">
          {{
            t("retention.expires", {
              date: new Intl.DateTimeFormat(locale, {
                dateStyle: "long",
              }).format(new Date(me.data.value.validUntil)),
            })
          }}
        </p>
        <p v-else>{{ t("retention.expiryUnknown") }}</p>
      </div>
      <section v-if="preferences" class="dashboard-card">
        <h2>{{ t("money.appearance") }}</h2>
        <form class="tariff-form" @submit.prevent="appearance">
          <label for="account-language">{{ t("language") }}</label><select
            id="account-language"
            v-model="locale"
          >
            <option value="de">Deutsch</option>
            <option value="en">English</option></select
          ><label for="account-theme">{{ t("ui.theme") }}</label
          ><select id="account-theme" v-model="preferences.theme">
            <option value="system">{{ t("ui.auto") }}</option>
            <option value="light">{{ t("ui.light") }}</option>
            <option value="dark">{{ t("ui.dark") }}</option></select
          ><button class="plain-button" :disabled="busy">
            {{ t("money.save") }}
          </button>
        </form>
        <RouterLink
          class="plain-button"
          :to="{
            path: '/app/jetzt',
            hash: '#layout',
            state: { installationId: installation.id },
          }"
          >{{ t("live.customize") }}</RouterLink
        >
      </section>
      <MyData v-if="authorized" />
      <p v-if="saved" role="status">{{ t("money.renameSaved") }}</p>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="more-links">
        <RouterLink class="plain-button" to="/hilfe">{{
          t("publicHelp.title")
        }}</RouterLink><RouterLink class="plain-button" to="/datenschutz">{{
          t("privacy")
        }}</RouterLink
        ><RouterLink class="plain-button" to="/impressum">{{
          t("imprint")
        }}</RouterLink>
      </div>
      <div>
        <button
          class="plain-button"
          :disabled="busy"
          :aria-describedby="
            retentionEnabled ? 'retention-logout-note' : undefined
          "
          @click="signOut"
        >
          {{ t("money.signOut") }}
        </button>
        <p v-if="retentionEnabled" id="retention-logout-note" class="small">
          {{ t("retention.logout") }}
        </p>
      </div>
    </div></AppShell
  >
</template>
