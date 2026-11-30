<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
import AuthHelp from "../AuthHelp.vue";
import StatusBand from "./StatusBand.vue";
import { useConnectivity } from "./connectivity";
import type { Status } from "./status";
import type { Theme } from "./ThemeSelect.vue";
export type Destination = "jetzt" | "verlauf" | "geld" | "mehr";
withDefaults(
  defineProps<{
    demo?: boolean;
    installations?: { id: string; name: string }[];
    selectedId?: string;
    enabled?: Destination[];
    active?: Status[];
    retryAt?: string;
    theme?: Theme;
  }>(),
  {
    installations: () => [],
    selectedId: undefined,
    enabled: () => ["jetzt"],
    active: () => [],
    retryAt: undefined,
    theme: "auto",
  },
);
const emit = defineEmits<{ select: [id: string]; rename: []; reconnect: [] }>();
const offline = useConnectivity(() => emit("reconnect"));
const { t, locale } = useI18n();
const id = useId();
const paths = {
  jetzt: "M3 12 12 3l9 9M6 10v11h12V10",
  verlauf: "M3 3v18h18M6 16l5-6 4 3 6-8",
  geld: "M18 5a8 8 0 1 0 0 14M3 10h12M3 14h10",
  mehr: "M4 6h16M4 12h16M4 18h16",
};
</script>
<template>
  <div
    class="app-shell"
    :data-theme="theme"
    :class="{ 'app-offline': offline }"
  >
    <header class="app-topbar">
      <nav :aria-label="t('language')">
        <label class="sr-only" for="language">{{ t("language") }}</label><select
          id="language"
          v-model="locale"
        >
          <option value="de">DE</option>
          <option value="en">EN</option>
        </select>
      </nav>
      <div v-if="installations.length > 1" class="app-installation-switch">
        <label class="sr-only" :for="id">{{
          t("ui.installation")
        }}</label><select
          :id="id"
          :value="selectedId"
          @change="emit('select', ($event.target as HTMLSelectElement).value)"
        >
          <option v-for="item in installations" :key="item.id" :value="item.id">
            {{ item.name }}
          </option></select
        ><button class="plain-button" type="button" @click="emit('rename')">
          {{ t("ui.rename") }}
        </button>
      </div>
      <div class="app-help">
        <slot name="help"
          ><RouterLink
            v-if="demo"
            class="icon-button"
            to="/hilfe"
            :aria-label="t('auth.help')"
            >?</RouterLink
          ><AuthHelp v-else
        /></slot>
      </div>
    </header>
    <nav class="app-navigation" :aria-label="t('ui.navigation')">
      <template v-for="(path, destination) in paths" :key="destination">
        <RouterLink
          v-if="enabled.includes(destination)"
          :to="
            demo
              ? '/beispiel'
              : {
                  path: `/app/${destination}`,
                  state: { installationId: selectedId },
                }
          "
          ><svg viewBox="0 0 24 24" aria-hidden="true"><path :d="path" /></svg
          ><span>{{ t(`ui.nav.${destination}`) }}</span></RouterLink
        >
      </template>
      <slot name="primary-action" />
    </nav>
    <main id="main" class="app-content">
      <StatusBand
        :active="offline ? ['offline', ...active] : active"
        :retry-at="retryAt"
      />
      <div class="app-readings"><slot /></div>
    </main>
  </div>
</template>
