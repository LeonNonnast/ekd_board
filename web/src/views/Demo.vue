<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import Dashboard from "./Dashboard.vue";
import data from "../demo/data.json";
import type { Snapshot } from "../live/stream";
import type { Series } from "../api/client";
const { t } = useI18n();
const scenario = ref(0);
const band = ref<HTMLElement>();
const bandHeight = ref(0);
let observer: ResizeObserver | undefined;
onMounted(() => {
  observer = new ResizeObserver(() => {
    bandHeight.value = band.value?.getBoundingClientRect().height ?? 0;
  });
  if (band.value) observer.observe(band.value);
});
onUnmounted(() => observer?.disconnect());
// JSON is produced by the Go simulator and the same mapping used by live routes.
const example = computed(() => ({
  snapshot: {
    ...data[scenario.value]!.snapshot,
    type: "snapshot",
    streamId: "1",
  } as Snapshot,
  series: data[scenario.value]!.series as Series,
}));
</script>
<template>
  <div class="demo-view" :style="{ '--demo-banner-height': `${bandHeight}px` }">
    <aside ref="band" class="demo-band" :aria-label="t('demo.banner')">
      <strong>{{ t("demo.banner") }}</strong><RouterLink
        class="text-link"
        to="/app/anmelden"
        >{{ t("demo.connect") }}</RouterLink
      >
    </aside>
    <section class="demo-scenario" :aria-label="t('demo.scenario')">
      <label for="scenario">{{ t("demo.scenario") }}</label><select
        id="scenario"
        v-model.number="scenario"
      >
        <option :value="0">{{ t("demo.gap") }}</option>
        <option :value="1">{{ t("demo.night") }}</option>
      </select>
    </section>
    <Dashboard
      :installation="{
        id: example.snapshot.installationId,
        timezone: 'Europe/Berlin',
        name: t('demo.title'),
        channels: [],
      }"
      :name="t('demo.title')"
      :authorized="false"
      :multiple="false"
      :demo="example"
    />
  </div>
</template>
