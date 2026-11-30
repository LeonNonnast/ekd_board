<script setup lang="ts">
import { ref, useId } from "vue";
import { useI18n } from "vue-i18n";
export interface Explanation {
  definition: string;
  calculation: string;
  period: string;
  timeZone: string;
  dataAsOf: string;
  version: string;
  completeness: string;
}
defineProps<{ explanation: Explanation; title?: string }>();
const { t } = useI18n();
const id = useId();
const dialog = ref<HTMLDialogElement>();
const trigger = ref<HTMLButtonElement>();
const closeButton = ref<HTMLButtonElement>();
let startY = 0;
function close() {
  dialog.value?.close();
}
function restore() {
  trigger.value?.focus();
}
function swipe(event: TouchEvent) {
  if (
    event.changedTouches[0] &&
    event.changedTouches[0].clientY - startY > 80 &&
    dialog.value?.scrollTop === 0
  )
    close();
}
</script>
<template>
  <button
    ref="trigger"
    type="button"
    class="icon-button"
    :aria-label="title || t('ui.explain')"
    aria-haspopup="dialog"
    @click="dialog?.showModal()"
  >
    ?
  </button>
  <dialog
    ref="dialog"
    class="help-sheet app-explainer"
    :aria-labelledby="id"
    @close="restore"
    @keydown.tab.prevent="closeButton?.focus()"
    @cancel.prevent="close"
    @touchstart="startY = $event.touches[0]?.clientY ?? 0"
    @touchend="swipe"
  >
    <div class="sheet-header">
      <h2 :id="id">{{ title || t("ui.explain") }}</h2>
      <button
        ref="closeButton"
        type="button"
        class="plain-button"
        autofocus
        @click="close"
      >
        {{ t("auth.close") }}
      </button>
    </div>
    <div class="sheet-content">
      <section>
        <h3>{{ t("ui.meaning") }}</h3>
        <p>{{ explanation.definition }}</p>
      </section>
      <section>
        <h3>{{ t("ui.calculation") }}</h3>
        <p>{{ explanation.calculation }}</p>
        <dl>
          <template
            v-for="field in [
              'period',
              'timeZone',
              'dataAsOf',
              'version',
            ] as const"
            :key="field"
          >
            <dt>{{ t(`ui.${field}`) }}</dt>
            <dd>{{ explanation[field] }}</dd>
          </template>
        </dl>
      </section>
      <section>
        <h3>{{ t("ui.completeness") }}</h3>
        <p>{{ explanation.completeness }}</p>
      </section>
    </div>
  </dialog>
</template>
