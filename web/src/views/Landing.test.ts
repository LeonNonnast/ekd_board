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
    "renders complete %s content and login link",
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
      expect(wrapper.find('a[href="/app/login"]').exists()).toBe(true);
      expect(wrapper.findAll("article")).toHaveLength(4);
      expect(wrapper.find("svg").attributes("aria-label")).toContain(
        locale === "de" ? "Keine Live-Daten" : "No live data",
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
