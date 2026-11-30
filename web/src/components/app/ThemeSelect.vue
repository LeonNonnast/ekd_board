<script setup lang="ts">
import { useId } from "vue";
import { useI18n } from "vue-i18n";
export type Theme = "light" | "dark" | "auto";
defineProps<{ modelValue: Theme }>();
defineEmits<{ "update:modelValue": [value: Theme] }>();
const id = useId();
const { t } = useI18n();
</script>
<template>
  <label :for="id">{{ t("ui.theme") }}</label><select
    :id="id"
    :value="modelValue"
    @change="
      $emit(
        'update:modelValue',
        ($event.target as HTMLSelectElement).value as Theme,
      )
    "
  >
    <option
      v-for="theme in ['auto', 'light', 'dark'] as const"
      :key="theme"
      :value="theme"
    >
      {{ t(`ui.${theme}`) }}
    </option>
  </select>
</template>
