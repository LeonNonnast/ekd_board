import { mount, flushPromises } from "@vue/test-utils";
import { describe, it, expect, vi } from "vitest";
import { makeI18n, messages } from "../i18n";
import Landing from "./Landing.vue";
const animate = vi.fn();
vi.mock("../animation", () => ({
  animateLanding: () => {
    animate();
    return () => {};
  },
}));
describe("public landing", () => {
  it.each(["de", "en"])(
    "renders complete %s content without a login link",
    async (locale) => {
      const wrapper = mount(Landing, {
        global: {
          plugins: [makeI18n(locale)],
          stubs: {
            RouterLink: {
              props: ["to"],
              template: '<a :href="to"><slot /></a>',
            },
          },
        },
      });
      await flushPromises();
      expect(wrapper.find("h1").text()).toBe(
        messages[locale as "de" | "en"].headline,
      );
      expect(wrapper.find('a[href="/app/login"]').exists()).toBe(false);
      expect(wrapper.findAll("article")).toHaveLength(4);
      expect(wrapper.find("svg").attributes("aria-label")).toContain(
        locale === "de" ? "ohne Messwerte" : "without measurements",
      );
      expect(animate).not.toHaveBeenCalled();
      wrapper.unmount();
    },
  );
  it("keeps language dictionaries complete", () => {
    expect(Object.keys(messages.de).sort()).toEqual(
      Object.keys(messages.en).sort(),
    );
  });
});

describe("public copy guard", () => {
  const forbidden =
    /kostenlos|werbefrei|\bfree\b|ad-free|entwicklung|development|folgt|coming soon|geplant|planned|\bbeta\b|entwurf|draft|\[|kein tracking|no tracking/i;
  it.each(["de", "en"] as const)(
    "excludes prohibited copy from %s",
    (locale) => {
      for (const value of Object.values(messages[locale])) {
        expect(value).not.toMatch(forbidden);
      }
    },
  );
});
