<script setup lang="ts">
import RetentionBands from "../retention/Bands.vue";
import { ref, nextTick, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { login, getMe, ApiError, type Installation } from "../api/client";
import AppShell from "../components/app/AppShell.vue";
import AuthHelp from "../components/AuthHelp.vue";
defineProps<{ installation: Installation }>();
const { t, locale } = useI18n(),
  router = useRouter(),
  cache = useQueryClient();
const me = useQuery({
  queryKey: ["me"],
  queryFn: ({ signal }) => getMe(signal),
});
const key = ref(""),
  error = ref(""),
  busy = ref(false),
  message = ref<HTMLElement>();
const controller = new AbortController();
async function replace() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await login(key.value, controller.signal, true);
    key.value = "";
    cache.clear();
    await router.replace("/app/mehr");
  } catch (e) {
    key.value = "";
    error.value =
      e instanceof ApiError
        ? ["account_mismatch", "account_conflict"].includes(e.code)
          ? t("retention.conflict")
          : t(e.state.key)
        : t("auth.unknown");
    await nextTick();
    message.value?.focus();
  } finally {
    busy.value = false;
  }
}
onUnmounted(() => {
  key.value = "";
  controller.abort();
});
</script>
<template>
  <AppShell
    :selected-id="installation.id"
    :enabled="['jetzt', 'verlauf', 'geld', 'mehr']"
    ><div class="money-page">
      <RetentionBands />
      <h1>{{ t("retention.myKey") }}</h1>
      <p v-if="me.data.value?.validUntil">
        {{
          t("retention.expires", {
            date: new Intl.DateTimeFormat(locale, { dateStyle: "long" }).format(
              new Date(me.data.value.validUntil),
            ),
          })
        }}
      </p>
      <p v-else>{{ t("retention.expiryUnknown") }}</p>
      <p>{{ t("retention.keyTrust") }}</p>
      <form class="tariff-form" @submit.prevent="replace">
        <label for="replacement-key">{{ t("retention.replace") }}</label><input
          id="replacement-key"
          v-model="key"
          type="password"
          autocomplete="off"
          autocapitalize="none"
          spellcheck="false"
          required
          :disabled="busy"
        /><button class="plain-button" :disabled="busy">
          {{ t("retention.replace") }}
        </button>
      </form>
      <AuthHelp />
      <p v-if="error" ref="message" role="alert" tabindex="-1">{{ error }}</p>
    </div></AppShell
  >
</template>
