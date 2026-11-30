<script setup lang="ts">
import { useI18n } from "vue-i18n";
import Button from "../components/ui/Button.vue";
const { t } = useI18n();
</script>
<template>
  <main id="main" class="document">
    <p class="kicker">Energy Dashboard</p>
    <h1>{{ t("loginTitle") }}</h1>
    <p id="login-note">{{ t("loginText") }}</p>
    <form aria-describedby="login-note" @submit.prevent>
      <label for="key">{{ t("key") }}</label><input
        id="key"
        type="password"
        disabled
        autocomplete="off"
        :placeholder="t('unavailable')"
      /><Button disabled>{{ t("login") }}</Button>
    </form>
    <RouterLink to="/">{{ t("back") }}</RouterLink>
  </main>
</template>
