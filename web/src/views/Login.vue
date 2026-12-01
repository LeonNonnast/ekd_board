<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useQueryClient } from "@tanstack/vue-query";
import SupportDetails from "../components/SupportDetails.vue";
import AuthHelp from "../components/AuthHelp.vue";
import { ApiError, getInstallations, getMe, login } from "../api/client";
import { actionKeys } from "../ux/states";
const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const cache = useQueryClient();
const input = ref<HTMLInputElement>();
const help = ref<InstanceType<typeof AuthHelp>>();
const errorCard = ref<HTMLElement>();
const shown = ref(false);
const busy = ref(false);
const elapsed = ref(0);
const step = ref(0);
const offline = ref(!navigator.onLine);
const apiError = ref<ApiError>();
const notice = ref("");
const remaining = ref(0);
const welcome = ref(route.query.reason === "expired");
let controller: AbortController | undefined;
let attempt = 0;
let timer: ReturnType<typeof setInterval> | undefined;
let retryAt = 0;
const errorText = computed(() =>
  apiError.value
    ? t(apiError.value.state.key, {
        minutes: Math.max(1, Math.ceil(remaining.value / 60)),
      })
    : "",
);
async function announce(error: ApiError) {
  apiError.value = error;
  retryAt = Date.now() + error.retryAfterSeconds * 1000;
  remaining.value = error.retryAfterSeconds;
  await nextTick();
  errorCard.value?.focus();
}
function connectivity() {
  offline.value = !navigator.onLine;
}
async function submit() {
  if (busy.value || offline.value || remaining.value > 0) return;
  // Read only from this form's DOM, including autofill. Clear before any I/O.
  const key = (input.value?.value ?? "").replace(/\s/g, "");
  if (input.value) input.value.value = "";
  shown.value = false;
  notice.value = "";
  apiError.value = undefined;
  if (key.length > 2048 || !/^v1_[0-9]+_[A-Za-z0-9_-]+$/.test(key)) {
    await announce(new ApiError("invalid_request"));
    return;
  }
  controller?.abort();
  const current = ++attempt;
  const abort = new AbortController();
  controller = abort;
  busy.value = true;
  step.value = 0;
  elapsed.value = 0;
  await cache.cancelQueries();
  cache.clear();
  try {
    const me = await login(key, abort.signal);
    if (current !== attempt) return;
    cache.setQueryData(["me"], me);
    step.value = 1;
    const installations = await cache.fetchQuery({
      queryKey: ["installations"],
      queryFn: () => getInstallations(abort.signal),
      retry: false,
    });
    if (current !== attempt) return;
    if (!installations.length) throw new ApiError("no_installation");
    step.value = 2;
    await router.replace(
      installations.length === 1 ? "/app/jetzt" : "/app/anlagen",
    );
  } catch (error) {
    if (current !== attempt) return;
    cache.clear();
    await announce(
      error instanceof ApiError ? error : new ApiError("internal_error"),
    );
  } finally {
    if (current === attempt) {
      busy.value = false;
      controller = undefined;
    }
  }
}
function cancel() {
  ++attempt;
  controller?.abort();
  controller = undefined;
  void cache.cancelQueries();
  cache.clear();
  busy.value = false;
  notice.value = "auth.cancelled";
  void nextTick(() => input.value?.focus());
}
async function paste() {
  try {
    if (!input.value) return;
    input.value.value = await navigator.clipboard.readText();
    notice.value = "";
  } catch {
    notice.value = "auth.pasteFallback";
  }
  input.value?.focus();
}
function errorAction() {
  if (apiError.value?.state.action === "reload") {
    window.location.reload();
    return;
  }
  if (apiError.value?.state.action === "live") {
    void router.replace("/app/jetzt");
    return;
  }
  if (apiError.value?.state.action === "help") help.value?.open();
  else input.value?.focus();
}
onMounted(async () => {
  window.addEventListener("online", connectivity);
  window.addEventListener("offline", connectivity);
  timer = setInterval(() => {
    if (busy.value) elapsed.value++;
    remaining.value = Math.max(0, Math.ceil((retryAt - Date.now()) / 1000));
  }, 1000);
  // Valid returning users bypass the form, without an EKD request on public pages.
  const current = attempt;
  const resume = new AbortController();
  controller = resume;
  try {
    const me = await getMe(resume.signal);
    if (current !== attempt) return;
    cache.setQueryData(["me"], me);
    const installations = await cache.fetchQuery({
      queryKey: ["installations"],
      queryFn: () => getInstallations(resume.signal),
      retry: false,
    });
    if (current !== attempt) return;
    if (installations.length)
      await router.replace(
        installations.length === 1 ? "/app/jetzt" : "/app/anlagen",
      );
  } catch {
    /* No prior browser state is needed or persisted for the form. */
  } finally {
    if (current === attempt) controller = undefined;
  }
});
onBeforeUnmount(() => {
  ++attempt;
  controller?.abort();
  clearInterval(timer);
  window.removeEventListener("online", connectivity);
  window.removeEventListener("offline", connectivity);
});
</script>
<template>
  <main id="main" class="login-page">
    <div class="login-heading">
      <h1>{{ t("auth.title") }}</h1>
      <div
        v-if="route.query.reason === 'deleted'"
        role="status"
        class="dashboard-card"
      >
        <p>{{ t("myData.deleted") }}</p>
        <p>{{ t("myData.backups") }}</p>
      </div>
      <AuthHelp ref="help" @ready="input?.focus()" />
    </div>
    <template v-if="welcome">
      <p>{{ t("auth.welcome") }}</p>
      <p>{{ t("auth.passwordManager") }}</p>
    </template>
    <form class="login-form" @submit.prevent="submit">
      <input
        class="sr-only"
        name="username"
        autocomplete="username"
        value="EKD AMPERE.IQ"
        tabindex="-1"
        aria-hidden="true"
        readonly
      />
      <label for="api-key">{{ t("auth.key") }}</label>
      <div class="key-input">
        <input
          id="api-key"
          ref="input"
          name="password"
          :type="shown ? 'text' : 'password'"
          autocomplete="current-password"
          autocapitalize="none"
          :spellcheck="false"
          :disabled="busy"
          :aria-invalid="!!apiError"
          :aria-describedby="apiError ? 'login-error' : undefined"
        />
        <button
          type="button"
          class="icon-button"
          :aria-label="t(shown ? 'auth.hide' : 'auth.show')"
          :aria-pressed="shown"
          :disabled="busy"
          @click="shown = !shown"
        >
          <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true">
            <path
              d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Z"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
            />
            <circle
              cx="12"
              cy="12"
              r="3"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
            />
          </svg>
        </button>
      </div>
      <button
        type="button"
        class="plain-button paste-button"
        :disabled="busy"
        @click="paste"
      >
        {{ t("auth.paste") }}
      </button>
      <p v-if="notice" role="status">{{ t(notice) }}</p>
      <p v-if="offline" role="status">{{ t("auth.offline") }}</p>
      <div
        v-if="apiError"
        id="login-error"
        ref="errorCard"
        class="error-card"
        tabindex="-1"
        role="alert"
        aria-atomic="true"
      >
        <p>{{ errorText }}</p>
        <button
          v-if="apiError.state.action !== 'wait'"
          type="button"
          class="plain-button"
          @click="errorAction"
        >
          {{ t(actionKeys[apiError.state.action]) }}
        </button>
        <SupportDetails :error="apiError" />
      </div>
      <div v-if="busy" class="login-progress">
        <ol :aria-label="t('auth.progress')">
          <li
            v-for="(label, index) in [
              'auth.sending',
              'auth.checking',
              'auth.opening',
            ]"
            :key="label"
            :aria-current="index === step ? 'step' : undefined"
          >
            {{ t(label) }}
          </li>
        </ol>
        <p role="status" aria-live="polite">
          {{
            elapsed >= 15
              ? t("auth.verySlow")
              : elapsed >= 3
                ? t("auth.slow")
                : t("auth.progress")
          }}
        </p>
        <button type="button" class="plain-button" @click="cancel">
          {{ t("auth.cancel") }}
        </button>
      </div>
      <div class="login-primary">
        <button
          type="submit"
          class="button"
          :disabled="busy || offline || remaining > 0"
        >
          {{ t("auth.signIn") }}
        </button>
      </div>
    </form>
  </main>
</template>
