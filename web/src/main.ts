import { createApp } from "vue";
import { createRouter, createWebHistory } from "vue-router";
import App from "./App.vue";
import { makeI18n } from "./i18n";
import "./style.css";
const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", component: () => import("./views/Landing.vue") },
    { path: "/app/login", component: () => import("./views/Landing.vue") },
    {
      path: "/impressum",
      component: () => import("./views/Legal.vue"),
      props: { kind: "imprint" },
    },
    {
      path: "/datenschutz",
      component: () => import("./views/Legal.vue"),
      props: { kind: "privacy" },
    },
    {
      path: "/:pathMatch(.*)*",
      component: () => import("./views/NotFound.vue"),
    },
  ],
  scrollBehavior: () => ({ top: 0 }),
});
const app = createApp(App).use(makeI18n()).use(router);
void router.isReady().then(() => app.mount("#app"));
