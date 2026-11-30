<script setup lang="ts">
import { useI18n } from "vue-i18n";
defineProps<{ kind: "imprint" | "privacy" }>();
const { t, tm } = useI18n();
</script>
<template>
  <main id="main" class="document">
    <h1>{{ t(kind) }}</h1>
    <section v-for="section in tm(`${kind}Sections`)" :key="section.title">
      <h2>{{ section.title }}</h2>
      <p>{{ section.text }}</p>
    </section>
    <section v-if="kind === 'privacy'">
      <h2>{{ t("sources") }}</h2>
      <ul>
        <li>
          <a href="https://railway.com/legal/privacy">Railway Privacy Policy</a>
        </li>
        <li>
          <a href="https://railway.com/legal/dpa">Railway Data Processing Addendum</a>
        </li>
        <li>
          <a href="https://eur-lex.europa.eu/eli/reg/2016/679/oj">DSGVO / GDPR</a>
        </li>
        <li>
          <a href="https://www.lfd.niedersachsen.de/">Landesbeauftragter für den Datenschutz Niedersachsen</a>
        </li>
      </ul>
    </section>
    <RouterLink class="text-link" to="/">{{ t("back") }}</RouterLink>
  </main>
</template>
