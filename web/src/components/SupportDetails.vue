<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import type { ApiError } from "../api/client";
const props = defineProps<{ error: ApiError }>();
const { t } = useI18n();
const notice = ref("");
async function copy() {
  try {
    await navigator.clipboard.writeText(
      [props.error.code, props.error.requestId, props.error.occurredAt]
        .filter(Boolean)
        .join("\n"),
    );
    notice.value = "auth.copiedSupport";
  } catch {
    notice.value = "auth.copyFallback";
  }
}
</script>
<template>
  <details class="support-details">
    <summary>{{ t("auth.support") }}</summary>
    <dl>
      <dt>{{ t("auth.supportCode") }}</dt>
      <dd>{{ error.code }}</dd>
      <template v-if="error.requestId">
        <dt>{{ t("auth.supportRequest") }}</dt>
        <dd>{{ error.requestId }}</dd>
      </template>
      <dt>{{ t("auth.supportTime") }}</dt>
      <dd>{{ error.occurredAt }}</dd>
    </dl>
    <button type="button" class="plain-button" @click="copy">
      {{ t("auth.copySupport") }}
    </button>
    <p v-if="notice" role="status">{{ t(notice) }}</p>
  </details>
</template>
