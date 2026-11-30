<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from "vue";
import { useI18n } from "vue-i18n";
const { t } = useI18n();
const root = ref<HTMLElement>();
let dispose: (() => void) | undefined;
let disposed = false;
onMounted(async () => {
  if (
    window.matchMedia("(prefers-reduced-motion: reduce)").matches ||
    !root.value
  )
    return;
  const { animateLanding } = await import("../animation");
  if (disposed || !root.value) return;
  const cleanup = await animateLanding(root.value);
  if (disposed) cleanup();
  else dispose = cleanup;
});
onBeforeUnmount(() => {
  disposed = true;
  dispose?.();
});
const features = ["live", "analysis", "battery", "finance"] as const;
</script>
<template>
  <main id="main" ref="root">
    <section class="hero">
      <div class="scene-copy">
        <p class="kicker">{{ t("kicker") }}</p>
        <h1>{{ t("headline") }}</h1>
        <p class="lede">{{ t("intro") }}</p>
        <div class="hero-actions">
          <RouterLink class="button" to="/app/login">{{
            t("login")
          }}</RouterLink><a href="#features">{{ t("explore") }}</a>
        </div>
        <p class="free">{{ t("free") }}</p>
        <p class="small">{{ t("provider") }}<br />{{ t("development") }}</p>
      </div>
      <figure class="energy-diagram">
        <svg viewBox="0 0 560 520" role="img" :aria-label="t('illustration')">
          <defs>
            <pattern
              id="dots"
              width="24"
              height="24"
              patternUnits="userSpaceOnUse"
            >
              <circle cx="1" cy="1" r="1" class="dot" />
            </pattern>
          </defs>
          <circle cx="280" cy="260" r="236" class="orbit" />
          <circle cx="280" cy="260" r="180" class="orbit" />
          <rect width="560" height="520" fill="url(#dots)" />
          <g class="connections">
            <path d="M280 120 V220 M280 280 V412 M245 260 H100 M315 260 H460" />
            <path
              class="flow"
              d="M280 120 V220 M280 280 V412 M245 260 H100 M315 260 H460"
            />
          </g>
          <g class="node">
            <rect x="224" y="45" width="112" height="90" rx="22" />
            <path
              d="M249 102 L258 68 H302 L311 102 Z M255 85 H305 M273 68 L269 102 M288 68 L291 102"
            />
            <text x="280" y="163">{{ t("pv") }}</text>
          </g>
          <g class="node core">
            <rect x="224" y="211" width="112" height="98" rx="24" />
            <path
              d="M251 258 L280 234 L309 258 M257 254 V285 H303 V254 M275 285 V267 H286 V285"
            />
            <text x="280" y="339">{{ t("house") }}</text>
          </g>
          <g class="node">
            <rect x="34" y="220" width="100" height="80" rx="20" />
            <rect x="61" y="243" width="46" height="30" rx="4" />
            <path
              d="M107 251 H112 V265 H107 M69 251 V265 M79 251 V265 M89 251 V265"
            />
            <text x="84" y="330">{{ t("battery") }}</text>
          </g>
          <g class="node">
            <rect x="426" y="220" width="100" height="80" rx="20" />
            <path
              d="M476 233 L459 285 M476 233 L493 285 M459 249 H493 M455 263 H497 M465 281 H487"
            />
            <text x="476" y="330">{{ t("grid") }}</text>
          </g>
          <circle cx="280" cy="418" r="7" class="energy-point" />
        </svg>
        <figcaption>
          {{ t("diagram") }}<span>{{ t("illustration") }}</span>
        </figcaption>
      </figure>
    </section>
    <section id="features" class="features section">
      <div class="reveal">
        <p class="kicker">{{ t("featureKicker") }}</p>
        <h2>{{ t("featureTitle") }}</h2>
        <p class="small">{{ t("planned") }}</p>
      </div>
      <div class="feature-grid">
        <article v-for="feature in features" :key="feature" class="reveal">
          <span class="feature-mark" aria-hidden="true">{{
            { live: "◉", analysis: "▥", battery: "▤", finance: "◎" }[feature]
          }}</span>
          <h3>{{ t(`${feature}Title`) }}</h3>
          <p>{{ t(`${feature}Text`) }}</p>
        </article>
      </div>
    </section>
    <section class="privacy section reveal">
      <div>
        <p class="kicker">{{ t("privateKicker") }}</p>
        <h2>{{ t("privateTitle") }}</h2>
      </div>
      <div>
        <p>{{ t("livePrivacy") }}</p>
        <p>{{ t("syncPrivacy") }}</p>
        <p class="small">{{ t("tracking") }}</p>
      </div>
    </section>
    <section class="closing section reveal">
      <p class="kicker">{{ t("free") }}</p>
      <h2>{{ t("closing") }}</h2>
      <RouterLink class="button" to="/app/login">{{ t("login") }}</RouterLink>
    </section>
  </main>
</template>
