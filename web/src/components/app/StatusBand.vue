<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { selectStatus, type Status } from "./status";
const props = withDefaults(
  defineProps<{ active: Status[]; retryAt?: string }>(),
  { retryAt: undefined },
);
const { t } = useI18n();
const current = computed(() => selectStatus(props.active));
const now = ref(Date.now());
let timer: ReturnType<typeof setInterval> | undefined;
onMounted(() => {
  timer = setInterval(() => {
    now.value = Date.now();
  }, 1000);
});
onUnmounted(() => clearInterval(timer));
const minutes = computed(() =>
  props.retryAt
    ? Math.max(0, Math.ceil((Date.parse(props.retryAt) - now.value) / 60000))
    : 0,
);
const notice = ref("");
watch(current, (value) => {
  notice.value = value ? t(`ui.status.${value}`) : t("ui.connected");
});
</script>
<template>
  <div class="sr-only" role="status" aria-live="polite" aria-atomic="true">
    {{ notice }}
  </div>
  <aside v-if="current" class="app-status" :aria-label="t('ui.statusLabel')">
    <span aria-hidden="true">ⓘ </span>{{ t(`ui.status.${current}`) }}
    <time
      v-if="current === 'limited' && retryAt && Number.isFinite(minutes)"
      :datetime="retryAt"
      >{{ t("ui.countdown", { minutes }) }}</time
    >
  </aside>
</template>
