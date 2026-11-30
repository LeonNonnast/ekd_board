import { mount, flushPromises } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { createMemoryHistory, createRouter } from "vue-router";
import { makeI18n } from "../i18n";
import Login from "./Login.vue";
import { errorState } from "../ux/states";
const key = ["v1", "1", "syntheticUnitOnly"].join("_");
afterEach(() => {
  vi.unstubAllGlobals();
});
describe("credential lifetime", () => {
  it.each([true, false])(
    "keeps the key out of Query caches on success=%s and clears native autofill",
    async (success) => {
      const cache = new QueryClient({
        defaultOptions: { queries: { retry: false } },
      });
      const router = createRouter({
        history: createMemoryHistory(),
        routes: [
          { path: "/app/anmelden", component: Login },
          {
            path: "/app/jetzt",
            component: { template: "<main>connected</main>" },
          },
        ],
      });
      await router.push("/app/anmelden");
      let body = "";
      vi.stubGlobal(
        "fetch",
        vi.fn(async (path: string, init?: RequestInit) => {
          if (path === "/v1/me")
            return new Response(JSON.stringify({ code: "session_expired" }), {
              status: 401,
            });
          if (path === "/v1/auth/login") {
            body = String(init?.body);
            expect(
              document.querySelector<HTMLInputElement>("#api-key")?.value,
            ).toBe("");
            return new Response(
              JSON.stringify(
                success
                  ? {
                      account: { access: "isolated_live" },
                      sessionExpiresAt: "2026-12-01T00:00:00Z",
                      validUntil: null,
                    }
                  : { code: "key_invalid" },
              ),
              { status: success ? 200 : 401 },
            );
          }
          return new Response(
            JSON.stringify([
              {
                id: "00000000-0000-4000-8000-000000000001",
                name: "",
                channels: [],
                timezone: "Europe/Berlin",
              },
            ]),
          );
        }),
      );
      const wrapper = mount(Login, {
        attachTo: document.body,
        global: {
          plugins: [
            makeI18n("de"),
            router,
            [VueQueryPlugin, { queryClient: cache }],
          ],
        },
      });
      await flushPromises();
      // No input event: compatible with native password-manager autofill.
      wrapper.get<HTMLInputElement>("#api-key").element.value = key;
      await wrapper.get("form").trigger("submit");
      await flushPromises();
      expect(JSON.parse(body)).toEqual({
        apiKey: key,
        confirmKeyChange: false,
      });
      expect(wrapper.get<HTMLInputElement>("#api-key").element.value).toBe("");
      expect(
        JSON.stringify(
          cache
            .getQueryCache()
            .getAll()
            .map((query) => query.state),
        ),
      ).not.toContain(key);
      expect(cache.getMutationCache().getAll()).toEqual([]);
      wrapper.unmount();
      cache.clear();
    },
  );
  it("uses the safe fallback for unknown and inherited error-code properties", () => {
    for (const code of [
      "toString",
      "__proto__",
      "provider_body_with_private_data",
      null,
      { code: "key_invalid" },
    ]) {
      expect(errorState(code)).toEqual({
        key: "auth.unknown",
        action: "retry",
      });
    }
  });
});
