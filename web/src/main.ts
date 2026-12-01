import { createApp } from "vue";
import { createRouter, createWebHistory } from "vue-router";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import App from "./App.vue";
import { makeI18n } from "./i18n";
import "./style.css";
const router = createRouter({
  history: createWebHistory(),
  routes: [
    ...(import.meta.env.DEV || import.meta.env.MODE === "test"
      ? [
          {
            path: "/app/_bausteine",
            component: () => import("./views/Storyboard.vue"),
            meta: { appShell: true },
          },
        ]
      : []),
    {
      path: "/beispiel",
      component: () => import("./views/Demo.vue"),
      meta: { appShell: true },
    },
    { path: "/hilfe", component: () => import("./views/Help.vue") },
    { path: "/", component: () => import("./views/Landing.vue") },
    { path: "/app/login", redirect: "/app/anmelden" },
    { path: "/app/anmelden", component: () => import("./views/Login.vue") },
    {
      path: "/app/anlagen",
      component: () => import("./views/Installations.vue"),
    },
    {
      path: "/app/jetzt",
      meta: { appShell: true },
      component: () => import("./views/Installations.vue"),
    },
    {
      path: "/app/verlauf",
      meta: { appShell: true },
      component: () => import("./views/Installations.vue"),
    },
    ...["geld", "strompreise", "mehr", "aufbewahren", "schluessel"].map(
      (page) => ({
        path: `/app/${page}`,
        meta: { appShell: true },
        component: () => import("./views/Installations.vue"),
      }),
    ),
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
  scrollBehavior: (to) => (to.hash ? { el: to.hash } : { top: 0 }),
});
const app = createApp(App)
  .use(makeI18n())
  .use(router)
  .use(VueQueryPlugin, {
    queryClient: new QueryClient({
      defaultOptions: {
        queries: {
          retry: false,
          refetchOnWindowFocus: false,
          refetchOnReconnect: false,
        },
      },
    }),
  });
void router.isReady().then(() => app.mount("#app"));

if ("serviceWorker" in navigator && import.meta.env.PROD) {
  window.addEventListener("load", () => {
    void navigator.serviceWorker.register("/sw.js").catch(() => {
      /* Online use remains available. */
    });
  });
}
