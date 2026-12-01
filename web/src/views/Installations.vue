<script setup lang="ts">
import { computed, watch, ref, nextTick, defineAsyncComponent } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import Dashboard from "./Dashboard.vue";
const Retention = defineAsyncComponent(() => import("./Retention.vue"));
const Key = defineAsyncComponent(() => import("./Key.vue"));
const Money = defineAsyncComponent(() => import("./Money.vue"));
const Tariffs = defineAsyncComponent(() => import("./Tariffs.vue"));
const More = defineAsyncComponent(() => import("./More.vue"));
const History = defineAsyncComponent(() => import("./History.vue"));
import SupportDetails from "../components/SupportDetails.vue";
import { ApiError, getInstallations, getMe } from "../api/client";
const router = useRouter();
const route = useRoute();
const { t } = useI18n();
const cache = useQueryClient();
const me = useQuery({
  queryKey: ["me"],
  queryFn: ({ signal }) => getMe(signal),
  retry: false,
  staleTime: 0,
});
const installations = useQuery({
  queryKey: ["installations"],
  queryFn: ({ signal }) => getInstallations(signal),
  enabled: computed(() => !!me.data.value && !me.isError.value),
  retry: false,
  staleTime: 0,
});
const selectedId = ref<string | undefined>(window.history.state.installationId);
const selected = computed(() => {
  const items = installations.data.value;
  return items?.find((item) => item.id === selectedId.value) ?? items?.[0];
});
const error = computed(() => me.error.value ?? installations.error.value);
const errorCard = ref<HTMLElement>();
watch(error, async (value) => {
  if (!value) return;
  if (value instanceof ApiError && value.state.action === "login") {
    cache.clear();
    await router.replace("/app/anmelden?reason=expired");
  } else {
    await nextTick();
    errorCard.value?.focus();
  }
});
watch(
  () => installations.data.value,
  (items) => {
    if (!items) return;
    if (!items.length) {
      cache.clear();
      void router.replace("/app/anmelden");
    } else if (items.length === 1 && route.path === "/app/anlagen")
      void router.replace("/app/jetzt");
  },
);
function choose(id: string) {
  selectedId.value = id;
  void router.replace({ path: "/app/jetzt", state: { installationId: id } });
}
</script>
<template>
  <component
    :is="
      route.path === '/app/aufbewahren'
        ? Retention
        : route.path === '/app/schluessel'
          ? Key
          : route.path === '/app/verlauf'
            ? History
            : route.path === '/app/geld'
              ? Money
              : route.path === '/app/strompreise'
                ? Tariffs
                : route.path === '/app/mehr'
                  ? More
                  : Dashboard
    "
    v-if="route.path !== '/app/anlagen' && selected && !error"
    :key="selected.id + route.path"
    :installation="selected"
    :authorized="me.data.value?.account.access === 'authorized'"
    :multiple="(installations.data.value?.length ?? 0) > 1"
    :name="
      selected.name ||
      t('auth.system', {
        number:
          (installations.data.value?.findIndex(
            (item) => item.id === selected?.id,
          ) ?? 0) + 1,
      })
    "
  />
  <main v-else id="main" class="login-page connected-page">
    <template v-if="!error && installations.data.value?.length">
      <template v-if="route.path === '/app/anlagen'">
        <h1>{{ t("auth.choose") }}</h1>
        <ul class="installation-list">
          <li v-for="(item, index) in installations.data.value" :key="item.id">
            <button
              class="plain-button installation-card"
              @click="choose(item.id)"
            >
              {{ item.name || t("auth.system", { number: index + 1 })
              }}<span class="small">{{ t("auth.noReadings") }}</span>
            </button>
          </li>
        </ul>
      </template>
    </template>
    <div
      v-else-if="error instanceof ApiError"
      ref="errorCard"
      class="error-card"
      tabindex="-1"
      role="alert"
    >
      <p>
        {{
          t(error.state.key, {
            minutes: Math.max(1, Math.ceil(error.retryAfterSeconds / 60)),
          })
        }}
      </p>
      <RouterLink class="text-link" to="/app/anmelden">{{
        t("auth.backToLogin")
      }}</RouterLink>
      <SupportDetails :error="error" />
    </div>
    <p v-else role="status">{{ t("auth.progress") }}</p>
  </main>
</template>
