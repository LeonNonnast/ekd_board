<script setup lang="ts">
import { watch } from "vue";
import { useI18n } from "vue-i18n";
const { t, locale } = useI18n();
watch(
  locale,
  (value) => {
    document.documentElement.lang = value;
    document.title = t("metaTitle");
    document
      .querySelector('meta[name="description"]')
      ?.setAttribute("content", t("metaDescription"));
  },
  { immediate: true },
);
</script>
<template>
  <a class="skip" href="#main">{{ t("skip") }}</a>
  <header class="header">
    <RouterLink class="brand" to="/">Energy Dashboard</RouterLink>
  </header>
  <RouterView />
  <footer>
    <p>{{ t("independent") }}</p>
    <div class="footer-links">
      <RouterLink to="/impressum">{{ t("imprint") }}</RouterLink>
      <RouterLink to="/datenschutz">{{ t("privacy") }}</RouterLink>
      <div class="language-control">
        <label for="language">{{ t("language") }}</label>
        <select id="language" v-model="locale">
          <option value="de">DE</option>
          <option value="en">EN</option>
        </select>
      </div>
    </div>
  </footer>
</template>
