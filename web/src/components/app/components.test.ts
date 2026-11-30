import { afterEach, describe, expect, it, vi } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { defineComponent, nextTick } from "vue";
import { createRouter, createMemoryHistory } from "vue-router";
import { makeI18n, messages } from "../../i18n";
import { ApiError } from "../../api/client";
import { states } from "../../ux/states";
import Value from "./Value.vue";
import StatusBand from "./StatusBand.vue";
import AppShell from "./AppShell.vue";
import Explainer from "./Explainer.vue";
import ErrorCard from "./ErrorCard.vue";
import Skeleton from "./Skeleton.vue";
import ThemeSelect from "./ThemeSelect.vue";
import { useConnectivity } from "./connectivity";
import { selectStatus, statusPriority } from "./status";
const global = () => ({ plugins: [makeI18n("de")] });
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});
describe("honest values", () => {
  it.each(["de", "en"])("renders three representations in %s", (locale) => {
    const wrapper = mount(Value, {
      props: {
        value: 0,
        unit: "kWh",
        status: "complete",
        description: "Solar",
      },
      global: { plugins: [makeI18n(locale)] },
    });
    expect(wrapper.text()).toContain(locale === "de" ? "0,0 kWh" : "0.0 kWh");
    wrapper.unmount();
  });
  it("marks partial data and suppresses invalid, missing and nonfinite numbers", async () => {
    const wrapper = mount(Value, {
      props: {
        value: -2.1,
        unit: "kW",
        status: "partial",
        description: "eingespeist",
      },
      global: global(),
    });
    expect(wrapper.text()).toContain("mindestens 2,1 kW eingespeist");
    for (const props of [
      { status: "invalid" },
      { status: "unavailable" },
      { status: "complete", value: null },
      { status: "complete", value: NaN },
      { status: "partial", value: Infinity },
    ] as const) {
      await wrapper.setProps(props);
      expect(wrapper.text()).toBe("– kein Messwert");
    }
  });
});
it("selects one band, hides normal and announces changes without countdown ticks", async () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-11-30T12:00Z"));
  const wrapper = mount(StatusBand, {
    props: { active: [], retryAt: "2026-11-30T12:02Z" },
    global: global(),
  });
  expect(wrapper.find("aside").exists()).toBe(false);
  expect(wrapper.get("[role=status]").text()).toBe("");
  for (const status of statusPriority) {
    await wrapper.setProps({ active: [status] });
    expect(wrapper.findAll("aside")).toHaveLength(1);
    expect(wrapper.get("[role=status]").text()).toBe(
      messages.de.ui.status[status],
    );
  }
  expect(selectStatus([...statusPriority].reverse())).toBe("offline");
  await wrapper.setProps({ active: ["limited"] });
  const announcement = wrapper.get("[role=status]").text();
  expect(wrapper.get("aside").text()).toContain("2 Minuten");
  vi.advanceTimersByTime(60000);
  await nextTick();
  expect(wrapper.get("aside").text()).toContain("1 Minuten");
  expect(wrapper.get("[role=status]").text()).toBe(announcement);
  vi.advanceTimersByTime(120000);
  await nextTick();
  expect(wrapper.get("aside").text()).toContain("0 Minuten");
  await wrapper.setProps({ active: [] });
  expect(wrapper.get("[role=status]").text()).toBe(messages.de.ui.connected);
  wrapper.unmount();
  expect(vi.getTimerCount()).toBe(0);
});
it("tracks offline hints, reconnects once and cleans up listeners", async () => {
  let online = true;
  vi.spyOn(navigator, "onLine", "get").mockImplementation(() => online);
  const reconnect = vi.fn();
  const wrapper = mount(
    defineComponent({
      setup: () => ({ offline: useConnectivity(reconnect) }),
      template: "<span>{{ offline }}</span>",
    }),
  );
  online = false;
  window.dispatchEvent(new Event("offline"));
  await nextTick();
  expect(wrapper.text()).toBe("true");
  online = true;
  window.dispatchEvent(new Event("online"));
  await nextTick();
  expect(wrapper.text()).toBe("false");
  window.dispatchEvent(new Event("online"));
  expect(reconnect).toHaveBeenCalledTimes(1);
  wrapper.unmount();
  online = false;
  window.dispatchEvent(new Event("offline"));
  online = true;
  window.dispatchEvent(new Event("online"));
  expect(reconnect).toHaveBeenCalledTimes(1);
});
it("only exposes available destinations and multiple-system controls", async () => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: "/:pathMatch(.*)*", component: { template: "<div />" } }],
  });
  await router.push("/app/jetzt");
  const wrapper = mount(AppShell, {
    global: { plugins: [makeI18n("de"), router] },
    props: { installations: [{ id: "a", name: "Haus" }] },
  });
  expect(wrapper.find(".app-installation-switch select").exists()).toBe(false);
  expect(wrapper.findAll("nav a")).toHaveLength(1);
  await wrapper.setProps({
    enabled: ["jetzt", "verlauf", "geld", "mehr"],
    installations: [
      { id: "a", name: "Haus" },
      { id: "b", name: "Garage" },
    ],
  });
  expect(wrapper.findAll("nav a")).toHaveLength(4);
  expect(wrapper.findAll("nav svg")).toHaveLength(4);
  await wrapper.get(".app-installation-switch select").setValue("b");
  expect(wrapper.emitted("select")).toEqual([["b"]]);
  await wrapper.get(".app-installation-switch button").trigger("click");
  expect(wrapper.emitted("rename")).toHaveLength(1);
  wrapper.unmount();
});
it.each(["light", "dark", "auto"] as const)(
  "emits theme %s for the account preference owner",
  async (theme) => {
    const wrapper = mount(ThemeSelect, {
      props: { modelValue: "auto" },
      global: global(),
    });
    await wrapper.get("select").setValue(theme);
    expect(wrapper.emitted("update:modelValue")).toEqual([[theme]]);
  },
);
it("shows backend explanation fields as text in three sections with unique labels", () => {
  const explanation = {
    definition: "<b>Solar</b>",
    calculation: "Summe",
    period: "Heute",
    timeZone: "Europe/Berlin",
    dataAsOf: "12:00",
    version: "2",
    completeness: "Teilweise",
  };
  const wrapper = mount(Explainer, {
    props: { explanation },
    global: global(),
  });
  expect(wrapper.findAll("section")).toHaveLength(3);
  expect(wrapper.find("b").exists()).toBe(false);
  for (const value of Object.values(explanation))
    expect(wrapper.text()).toContain(value);
  expect(wrapper.get("dialog").attributes("aria-labelledby")).toBe(
    wrapper.get("h2").attributes("id"),
  );
});
it.each(Object.keys(states))(
  "renders three error parts for %s without asserting or copying secrets",
  async (code) => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });
    const error = new ApiError(code, 0, "0123456789abcdef0123456789abcdef");
    const wrapper = mount(ErrorCard, { props: { error }, global: global() });
    expect(wrapper.get("p").text()).not.toContain(code);
    expect(wrapper.get("details").attributes("open")).toBeUndefined();
    await wrapper.get("section > button").trigger("click");
    expect(wrapper.emitted("action")).toHaveLength(1);
    await wrapper.get("details button").trigger("click");
    await flushPromises();
    expect(writeText).toHaveBeenCalledWith(
      [code, error.requestId, error.occurredAt].join("\n"),
    );
    expect(wrapper.text()).toContain(messages.de.auth.copiedSupport);
    writeText.mockRejectedValueOnce(new Error());
    await wrapper.get("details button").trigger("click");
    await flushPromises();
    expect(wrapper.text()).toContain(messages.de.auth.copyFallback);
  },
);
it.each(["value", "card", "flow"] as const)(
  "reserves %s geometry and offers slow-load actions",
  async (shape) => {
    vi.useFakeTimers();
    const wrapper = mount(Skeleton, { props: { shape }, global: global() });
    expect(wrapper.classes()).toContain(`app-size-${shape}`);
    expect(wrapper.find("p").exists()).toBe(false);
    vi.advanceTimersByTime(3000);
    await nextTick();
    expect(wrapper.get("[role=status]").text()).toBe(messages.de.ui.slow);
    vi.advanceTimersByTime(12000);
    await nextTick();
    await wrapper.findAll("button")[0]!.trigger("click");
    await wrapper.findAll("button")[1]!.trigger("click");
    expect(wrapper.emitted("cancel")).toHaveLength(1);
    expect(wrapper.emitted("retry")).toHaveLength(1);
    wrapper.unmount();
    expect(vi.getTimerCount()).toBe(0);
  },
);
