<script setup lang="ts">
import { useI18n } from "vue-i18n";
defineProps<{ kind: "imprint" | "privacy" }>();
const { t } = useI18n();
const privacySections = [
  "scope",
  "logs",
  "retention",
  "hosting",
  "browser",
  "rights",
  "objection",
  "complaint",
];
</script>
<template>
  <main id="main" class="document">
    <h1>{{ t(kind) }}</h1>
    <p v-if="kind === 'imprint'">{{ t("imprintBasis") }}</p>
    <section>
      <h2>{{ t("operatorTitle") }}</h2>
      <p class="address">{{ t("operatorText") }}</p>
      <h2>{{ t("contactTitle") }}</h2>
      <p>{{ t("contactText") }}</p>
    </section>
    <template v-if="kind === 'imprint'">
      <section v-for="section in ['responsible', 'dispute']" :key="section">
        <h2>{{ t(`${section}Title`) }}</h2>
        <p>{{ t(`${section}Text`) }}</p>
      </section>
    </template>
    <template v-else>
      <section v-for="section in privacySections" :key="section">
        <h2>{{ t(`${section}Title`) }}</h2>
        <p>{{ t(`${section}Text`) }}</p>
        <p v-if="section === 'hosting'">
          <a href="https://railway.com/legal/dpa">{{ t("dpaLink") }}</a>
        </p>
        <p v-if="section === 'complaint'">
          <a href="https://www.lfd.niedersachsen.de/">{{
            t("authorityLink")
          }}</a>
        </p>
      </section>
      <p>{{ t("updated") }}</p>
    </template>
    <RouterLink to="/">{{ t("back") }}</RouterLink>
  </main>
</template>
