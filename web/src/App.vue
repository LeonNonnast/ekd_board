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
  <header class="header">
    <RouterLink class="brand" to="/"><span class="brand-icon" aria-hidden="true">☀</span> Energy
      Dashboard</RouterLink>
    <nav :aria-label="t('features')">
      <label class="sr-only" for="language">{{ t("language") }}</label>
      <select id="language" v-model="locale">
        <option value="de">DE</option>
        <option value="en">EN</option>
      </select>
      <RouterLink class="nav-login" to="/app/login">{{
        t("login")
      }}</RouterLink>
    </nav>
  </header>
  <RouterView />
  <footer>
    <RouterLink class="brand" to="/">Energy Dashboard</RouterLink><span>{{ t("free") }}</span>
    <div>
      <RouterLink to="/impressum">{{ t("imprint") }}</RouterLink><RouterLink to="/datenschutz">{{ t("privacy") }}</RouterLink>
    </div>
  </footer>
</template>
