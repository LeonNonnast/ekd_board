<script setup lang="ts">
import { useI18n } from "vue-i18n";
import SupportDetails from "../SupportDetails.vue";
import type { ApiError } from "../../api/client";
import { actionKeys } from "../../ux/states";
defineProps<{ error: ApiError }>();
defineEmits<{ action: [] }>();
const { t } = useI18n();
</script>
<template>
  <section class="error-card" tabindex="-1" :aria-label="t('ui.problem')">
    <p>{{ t(error.state.key) }}</p>
    <button type="button" class="plain-button" @click="$emit('action')">
      {{ t(actionKeys[error.state.action]) }}
    </button>
    <SupportDetails :error="error" />
  </section>
</template>
