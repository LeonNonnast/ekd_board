<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
withDefaults(defineProps<{ shape?: "value" | "card" | "flow" }>(), {
  shape: "card",
});
defineEmits<{ cancel: []; retry: [] }>();
const { t } = useI18n();
const slow = ref(false),
  stalled = ref(false);
let slowTimer: ReturnType<typeof setTimeout>,
  stalledTimer: ReturnType<typeof setTimeout>;
onMounted(() => {
  slowTimer = setTimeout(() => {
    slow.value = true;
  }, 3000);
  stalledTimer = setTimeout(() => {
    stalled.value = true;
  }, 15000);
});
onUnmounted(() => {
  clearTimeout(slowTimer);
  clearTimeout(stalledTimer);
});
</script>
<template>
  <div
    class="app-skeleton"
    :class="`app-size-${shape}`"
    role="group"
    aria-busy="true"
    :aria-label="t('ui.loading')"
  >
    <span class="skeleton-line" aria-hidden="true"></span>
    <p v-if="slow" role="status">{{ t("ui.slow") }}</p>
    <div v-if="stalled" class="app-actions">
      <button class="plain-button" type="button" @click="$emit('cancel')">
        {{ t("auth.cancel") }}
      </button><button class="plain-button" type="button" @click="$emit('retry')">
        {{ t("auth.retry") }}
      </button>
    </div>
  </div>
</template>
