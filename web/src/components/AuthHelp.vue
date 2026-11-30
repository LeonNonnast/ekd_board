<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
const { t } = useI18n();
const emit = defineEmits<{ ready: [] }>();
const dialog = ref<HTMLDialogElement>();
const otherDevice = ref(false);
function open() {
  dialog.value?.showModal();
}
function close() {
  dialog.value?.close();
}
function ready() {
  close();
  emit("ready");
}
defineExpose({ open });
</script>
<template>
  <button
    type="button"
    class="icon-button"
    :aria-label="t('auth.help')"
    @click="open"
  >
    ?
  </button>
  <dialog
    ref="dialog"
    class="help-sheet"
    aria-labelledby="help-title"
    @click="$event.target === dialog && close()"
  >
    <div class="sheet-header">
      <h2 id="help-title">{{ t("auth.helpTitle") }}</h2>
      <button type="button" class="plain-button" autofocus @click="close">
        {{ t("auth.close") }}
      </button>
    </div>
    <div class="sheet-content">
      <RouterLink class="text-link" to="/hilfe#schluessel" @click="close">{{
        t("publicHelp.title")
      }}</RouterLink>
      <h3>{{ t("auth.getKey") }}</h3>
      <button type="button" class="text-link plain-button" @click="ready">
        {{ t("auth.haveKey") }}
      </button>
      <p>{{ t("auth.onDevice") }}</p>
      <div class="device-choice">
        <button
          type="button"
          class="plain-button"
          :aria-pressed="!otherDevice"
          @click="otherDevice = false"
        >
          {{ t("auth.yes") }}
        </button>
        <button
          type="button"
          class="plain-button"
          :aria-pressed="otherDevice"
          @click="otherDevice = true"
        >
          {{ t("auth.otherDevice") }}
        </button>
      </div>
      <ol class="key-steps">
        <li>{{ t("auth.step1") }}</li>
        <li>{{ t("auth.step2") }}</li>
        <li>{{ t("auth.step3") }}</li>
      </ol>
      <div
        class="instruction-image"
        role="img"
        :aria-label="t('auth.imageAlt')"
      >
        <span aria-hidden="true">Mehr → Konfiguration API-Zugang</span>
      </div>
      <details>
        <summary>{{ t("auth.cannotFind") }}</summary>
        <p>{{ t("auth.cannotFindText") }}</p>
      </details>
      <section class="qr-bridge" :class="{ 'show-bridge': otherDevice }">
        <h3>{{ t("auth.qrTitle") }}</h3>
        <img
          src="/assets/login-qr.svg"
          width="196"
          height="196"
          :alt="t('auth.qrAlt')"
        />
        <p>{{ t("auth.qrText") }}</p>
        <a
          class="text-link public-login-url"
          href="https://energy-dashboard.nonnast.dev/app/anmelden"
          >https://energy-dashboard.nonnast.dev/app/anmelden</a
        >
        <p>{{ t("auth.bridge") }}</p>
      </section>
      <h3>{{ t("auth.insertKey") }}</h3>
      <button type="button" class="button" @click="ready">
        {{ t("auth.copied") }}
      </button>
      <ul class="trust-lines">
        <li>{{ t("auth.trustRead") }}</li>
        <li>{{ t("auth.trustKey") }}</li>
        <li>{{ t("auth.trustData") }}</li>
      </ul>
      <p>{{ t("auth.passwordManager") }}</p>
      <p>{{ t("auth.phishing") }}</p>
      <RouterLink class="text-link" to="/datenschutz" @click="close">{{
        t("privacyDetails")
      }}</RouterLink>
    </div>
  </dialog>
</template>
