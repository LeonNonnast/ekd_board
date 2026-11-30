<script setup lang="ts">
import { useI18n } from "vue-i18n";
const { t } = useI18n();
function print() {
  window.print();
}
</script>
<template>
  <main id="main" class="public-help">
    <h1>{{ t("publicHelp.title") }}</h1>
    <nav class="help-index" :aria-label="t('publicHelp.contents')">
      <a
        v-for="section in [
          'schluessel',
          'fragen',
          'erkennen',
          'glossar',
          'daten',
        ]"
        :key="section"
        class="text-link"
        :href="`#${section}`"
        >{{ t(`publicHelp.sections.${section}`) }}</a
      >
    </nav>
    <section id="schluessel">
      <h2>{{ t("publicHelp.sections.schluessel") }}</h2>
      <ol class="key-steps">
        <li>{{ t("auth.step1") }}</li>
        <li>{{ t("auth.step2") }}</li>
        <li>{{ t("auth.step3") }}</li>
      </ol>
      <details>
        <summary>{{ t("auth.cannotFind") }}</summary>
        <p>{{ t("auth.cannotFindText") }}</p>
      </details>
      <button class="plain-button print-button" @click="print">
        {{ t("publicHelp.print") }}
      </button>
    </section>
    <section id="fragen">
      <h2>{{ t("publicHelp.sections.fragen") }}</h2>
      <details v-for="n in 6" :key="n">
        <summary>{{ t(`publicHelp.faq.q${n}`) }}</summary>
        <p>{{ t(`publicHelp.faq.a${n}`) }}</p>
      </details>
    </section>
    <section id="erkennen">
      <h2>{{ t("publicHelp.sections.erkennen") }}</h2>
      <p>
        {{ t("publicHelp.domain") }}
        <a class="text-link" href="https://energy-dashboard.nonnast.dev"
          >energy-dashboard.nonnast.dev</a
        >
      </p>
      <p>{{ t("auth.phishing") }}</p>
      <p>{{ t("independent") }}</p>
    </section>
    <section id="glossar">
      <h2>{{ t("publicHelp.sections.glossar") }}</h2>
      <dl>
        <template v-for="n in 5" :key="n"
          ><dt>{{ t(`publicHelp.glossary.t${n}`) }}</dt>
          <dd>{{ t(`publicHelp.glossary.d${n}`) }}</dd></template
        >
      </dl>
    </section>
    <section id="daten">
      <h2>{{ t("publicHelp.sections.daten") }}</h2>
      <p>{{ t("publicHelp.data") }}</p>
      <RouterLink class="text-link" to="/datenschutz">{{
        t("privacyDetails")
      }}</RouterLink>
    </section>
    <RouterLink class="button" to="/beispiel">{{ t("demo.try") }}</RouterLink>
  </main>
</template>
