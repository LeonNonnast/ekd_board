<script setup lang="ts">
// shadcn-vue ownership pattern: local source, semantic native button, cva variants.
import { cva } from "class-variance-authority";
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false });
const button = cva("button");
</script>
<template>
  <button :class="button()" :disabled="disabled"><slot /></button>
</template>
