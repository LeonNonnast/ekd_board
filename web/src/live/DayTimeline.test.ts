import { mount } from "@vue/test-utils";
import { expect, it } from "vitest";
import { makeI18n } from "../i18n";
import DayTimeline from "./DayTimeline.vue";
import type { Series } from "../api/client";
it("preserves elapsed time when a native interval is absent", () => {
  const series: Series = {
    window: {
      start: "2026-11-30T00:00:00Z",
      end: "2026-11-30T04:00:00Z",
      dataAsOf: "2026-11-30T04:00:00Z",
      timezone: "Europe/Berlin",
    },
    series: [
      {
        channel: "pv",
        method: "native",
        points: [
          {
            start: "2026-11-30T00:00:00Z",
            end: "2026-11-30T01:00:00Z",
            measurement: {
              value: 500,
              unit: "Wh",
              quality: "complete",
              coverage: {
                requestedSeconds: 3600,
                validSeconds: 3600,
                ratio: 1,
              },
            },
          },
          {
            start: "2026-11-30T03:00:00Z",
            end: "2026-11-30T04:00:00Z",
            measurement: {
              value: 1000,
              unit: "Wh",
              quality: "complete",
              coverage: {
                requestedSeconds: 3600,
                validSeconds: 3600,
                ratio: 1,
              },
            },
          },
        ],
      },
    ],
  };
  const wrapper = mount(DayTimeline, {
    props: { series },
    global: { plugins: [makeI18n()] },
  });
  const intervals = wrapper.findAll("rect.interval-background");
  expect(
    intervals.map((r) => [r.attributes("x"), r.attributes("width")]),
  ).toEqual([
    ["0", "90"],
    ["270", "90"],
  ]);
  expect(wrapper.get("rect.gap-background").attributes("width")).toBe("360");
  expect(
    wrapper.get('input[type="range"]').attributes("aria-valuetext"),
  ).toContain("01:00");
  wrapper.unmount();
});
