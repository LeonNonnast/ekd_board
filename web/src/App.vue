<script setup lang="ts">
import { watch } from "vue";
import { useI18n } from "vue-i18n";
const { t, locale } = useI18n();
watch(
  locale,
  (value) => {
    document.documentElement.lang = value;
  },
  { immediate: true },
);
</script>
<template>
  <a class="skip" href="#main">{{ t("skip") }}</a>
  <header v-if="!$route.meta.appShell" class="header">
    <RouterLink class="brand" to="/"> Energy Dashboard</RouterLink>
    <nav :aria-label="t('language')">
      <label class="sr-only" for="language">{{ t("language") }}</label>
      <select id="language" v-model="locale">
        <option value="de">DE</option>
        <option value="en">EN</option>
      </select>
      <RouterLink class="icon-button" to="/hilfe" :aria-label="t('auth.help')"
        >?</RouterLink
      >
    </nav>
  </header>
  <RouterView />
  <footer v-if="!$route.meta.appShell">
    <RouterLink class="brand" to="/">Energy Dashboard</RouterLink
    ><span>{{ t("independent") }}</span>
    <div>
      <RouterLink to="/hilfe">{{
        t("publicHelp.title")
      }}</RouterLink><RouterLink to="/impressum">{{ t("imprint") }}</RouterLink
      ><RouterLink to="/datenschutz">{{ t("privacy") }}</RouterLink>
    </div>
  </footer>
</template>
