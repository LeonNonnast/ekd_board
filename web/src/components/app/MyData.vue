<script setup lang="ts">
import { ref, onUnmounted, nextTick } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import { ApiError, createExport, deleteAccount } from "../../api/client";
const { t, locale } = useI18n();
const router = useRouter(),
  cache = useQueryClient();
const busy = ref(false),
  exportError = ref(""),
  deleteError = ref("");
const download = ref(""),
  expiresAt = ref(""),
  expired = ref(false);
const dialog = ref<HTMLDialogElement>(),
  trigger = ref<HTMLButtonElement>();
const confirmation = ref<HTMLInputElement>();
const step = ref(1),
  confirmed = ref(false);
const controller = new AbortController();
const timer = setInterval(() => {
  if (expiresAt.value && Date.now() >= Date.parse(expiresAt.value)) {
    download.value = "";
    expired.value = true;
  }
}, 1000);
async function prepare() {
  if (busy.value) return;
  busy.value = true;
  exportError.value = "";
  download.value = "";
  expired.value = false;
  try {
    const result = await createExport(locale.value, controller.signal);
    if (result.state !== "ready" || !result.expiresAt) throw new Error();
    download.value = `/v1/export/${encodeURIComponent(result.id)}`;
    expiresAt.value = result.expiresAt;
  } catch (e) {
    if (!controller.signal.aborted)
      exportError.value =
        e instanceof ApiError &&
        e.code !== "provider_unavailable" &&
        e.code !== "internal_error"
          ? t(e.state.key)
          : t("myData.exportFailed");
  } finally {
    busy.value = false;
  }
}
function open() {
  step.value = 1;
  confirmed.value = false;
  deleteError.value = "";
  dialog.value?.showModal();
}
async function confirmStep() {
  step.value = 2;
  await nextTick();
  confirmation.value?.focus();
}
async function remove() {
  if (busy.value || !confirmed.value || step.value !== 2) return;
  busy.value = true;
  deleteError.value = "";
  try {
    await deleteAccount(controller.signal);
    dialog.value?.close();
    await cache.cancelQueries();
    cache.clear();
    await router.replace({
      path: "/app/anmelden",
      query: { reason: "deleted" },
    });
  } catch (e) {
    if (!controller.signal.aborted)
      deleteError.value =
        e instanceof ApiError &&
        e.code !== "provider_unavailable" &&
        e.code !== "internal_error"
          ? t(e.state.key)
          : t("myData.deleteFailed");
  } finally {
    busy.value = false;
  }
}
onUnmounted(() => {
  controller.abort();
  clearInterval(timer);
});
</script>
<template>
  <div class="dashboard-card my-data" aria-labelledby="my-data-title">
    <h2 id="my-data-title">{{ t("myData.title") }}</h2>
    <button class="plain-button" :disabled="busy" @click="prepare">
      {{ t("myData.export") }}
    </button>
    <p v-if="busy && !dialog?.open" role="status">
      {{ t("myData.preparing") }}
    </p>
    <a
      v-if="download"
      class="plain-button"
      :href="download"
      download="energy-data.zip"
    >{{ t("myData.ready") }}</a>
    <p v-if="download" class="small">{{ t("myData.expiry") }}</p>
    <p v-if="expired" role="status">{{ t("myData.expired") }}</p>
    <p v-if="exportError" role="alert">{{ exportError }}</p>
    <button ref="trigger" class="plain-button" :disabled="busy" @click="open">
      {{ t("myData.erase") }}
    </button>
    <dialog
      ref="dialog"
      class="help-sheet"
      aria-labelledby="delete-title"
      @cancel="busy && $event.preventDefault()"
      @close="trigger?.focus()"
    >
      <div class="sheet-header">
        <h2 id="delete-title">{{ t("myData.erase") }}</h2>
        <button
          class="plain-button"
          :disabled="busy"
          autofocus
          @click="dialog?.close()"
        >
          {{ t("auth.close") }}
        </button>
      </div>
      <div class="sheet-content">
        <p>{{ t("myData.listIntro") }}</p>
        <ul>
          <li
            v-for="item in ['account', 'readings', 'credentials', 'jobs']"
            :key="item"
          >
            {{ t(`myData.items.${item}`) }}
          </li>
        </ul>
        <p>{{ t("myData.provider") }}</p>
        <p>{{ t("myData.backups") }}</p>
        <button v-if="step === 1" class="plain-button" @click="confirmStep">
          {{ t("myData.continue") }}
        </button>
        <form v-else class="tariff-form" @submit.prevent="remove">
          <label class="delete-confirm"><input
            ref="confirmation"
            v-model="confirmed"
            type="checkbox"
            :disabled="busy"
          />{{ t("myData.confirm") }}</label>
          <p>{{ t("myData.irreversible") }}</p>
          <button class="plain-button" :disabled="busy || !confirmed">
            {{ t("myData.final") }}
          </button>
        </form>
        <p v-if="deleteError" role="alert">{{ deleteError }}</p>
      </div>
    </dialog>
  </div>
</template>
<style scoped>
.my-data {
  display: grid;
  gap: 1rem;
}
.my-data > .plain-button {
  justify-self: start;
}
.delete-confirm {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-height: 48px;
}
.delete-confirm input {
  width: 24px;
  height: 24px;
  flex-shrink: 0;
}
</style>
