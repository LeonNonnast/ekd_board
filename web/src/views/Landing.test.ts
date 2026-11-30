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
    "renders complete %s content without inactive features",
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
      expect(wrapper.find('a[href="/app/anmelden"]').text()).toBe(
        messages[locale as "de" | "en"].connect,
      );
      const copy = messages[locale as "de" | "en"];
      expect(wrapper.find(".lede").text()).toBe(copy.intro);
      expect(wrapper.findAll("h2").map((heading) => heading.text())).toEqual([
        copy.simpleTitle,
        copy.togetherTitle,
        copy.flexibleTitle,
        copy.faqTitle,
        copy.privateTitle,
      ]);
      expect(wrapper.text()).toContain(copy.flexibleDetails);
      expect(wrapper.find("#privacy").text()).toContain(copy.privatePromise);
      expect(wrapper.find("#privacy").text()).toContain(copy.syncPrivacy);
      expect(wrapper.findAll("article")).toHaveLength(0);
      expect(wrapper.find("svg").attributes("aria-label")).toContain(
        locale === "de" ? "Keine Live-Daten" : "No live data",
      );
      expect(animate).not.toHaveBeenCalled();
      wrapper.unmount();
    },
  );
  it("excludes promises and development labels from visible catalogs", () => {
    const forbidden =
      /kostenlos|werbefrei|\bfree\b|ad-free|kein Tracking|no tracking|keine Tracker|no trackers|in entwicklung|folgt|geplant|\bbeta\b|entwurf|coming soon|planned|in development|\bdraft\b/i;
    expect(JSON.stringify(messages)).not.toMatch(forbidden);
  });
  it("keeps translated text free of HTML", () => {
    expect(JSON.stringify(messages)).not.toMatch(/<\/?[a-z][^>]*>/i);
  });
  it("keeps language dictionaries complete", () => {
    expect(Object.keys(messages.de).sort()).toEqual(
      Object.keys(messages.en).sort(),
    );
  });
});
