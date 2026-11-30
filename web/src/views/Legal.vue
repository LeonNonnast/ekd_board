<script setup lang="ts">
import { useI18n } from "vue-i18n";
defineProps<{ kind: "imprint" | "privacy" }>();
const { t } = useI18n();
</script>
<template>
  <main id="main" class="document">
    <p class="kicker">{{ t("draft") }}</p>
    <h1>{{ t(kind) }}</h1>
    <p>{{ t(`${kind}Text`) }}</p>
    <RouterLink to="/">{{ t("back") }}</RouterLink>
  </main>
</template>
