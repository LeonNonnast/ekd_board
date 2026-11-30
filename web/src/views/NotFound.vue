<script setup lang="ts">
import { useI18n } from "vue-i18n";
const { t } = useI18n();
</script>
<template>
  <main id="main" class="document">
    <h1>{{ t("missing") }}</h1>
    <RouterLink to="/">{{ t("back") }}</RouterLink>
  </main>
</template>
