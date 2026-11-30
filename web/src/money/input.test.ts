import { describe, it, expect } from "vitest";
import { parsePrice, localMidnight } from "./input";
describe("prices", () => {
  it.each([
    ["0,35", "35.00"],
    ["35", "35.00"],
    ["35,5", "35.50"],
    ["0", "0.00"],
    ["8,20", "8.20"],
    ["", undefined],
    ["abc", null],
    ["-1", null],
    ["35,555", null],
    ["1e2", null],
    ["1,2.3", null],
    ["1000001", null],
  ])("%s", (input, expected) =>
    expect(parsePrice(input as string)).toBe(expected),
  );
  it("uses local calendar midnight across daylight saving", () => {
    expect(localMidnight("2026-03-29")).toBe("2026-03-28T23:00:00.000Z");
    expect(localMidnight("2026-10-25")).toBe("2026-10-24T22:00:00.000Z");
    expect(localMidnight("2026-02-31")).toBeUndefined();
  });
});

import { formatEuro } from "./format";
it("rounds only the visible euro amount, including the half-euro boundary", () => {
  expect(formatEuro("52.490000", "de")).toMatch(/^52\s€$/);
  expect(formatEuro("52.500000", "de")).toMatch(/^53\s€$/);
  expect(formatEuro("0.175000", "de")).toMatch(/^0\s€$/);
  expect(formatEuro("1234.500000", "en")).toBe("€1,235");
});
