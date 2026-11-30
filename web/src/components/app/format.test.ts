import { describe, expect, it } from "vitest";
import { formatTime, formatValue } from "./format";
describe("U04 display formatting without energy calculations", () => {
  it.each([
    [1000, "W", "1,0 kW", "1.0 kW"],
    [500, "Wh", "0,5 kWh", "0.5 kWh"],
    [3.24, "kW", "3,2 kW", "3.2 kW"],
    [1234.4, "kWh", "1.234 kWh", "1,234 kWh"],
    [9.44, "kWh", "9,4 kWh", "9.4 kWh"],
    [10.4, "kWh", "10 kWh", "10 kWh"],
    [14.5, "EUR", "15 €", "15 €"],
    [20.4, "%", "20 %", "20 %"],
    [0, "kW", "0,0 kW", "0.0 kW"],
    [-3.24, "kW", "3,2 kW", "3.2 kW"],
    [-0, "kW", "0,0 kW", "0.0 kW"],
  ] as const)("%s %s localizes and rounds", (value, unit, de, en) => {
    expect(formatValue(value, unit, "de")).toBe(de);
    expect(formatValue(value, unit, "en")).toBe(en);
  });
  it("uses the supplied time zone and locale", () => {
    expect(formatTime("2026-11-30T13:30:00Z", "de", "Europe/Berlin")).toBe(
      "14:30",
    );
    expect(formatTime("2026-11-30T13:30:00Z", "en", "Europe/Berlin")).toMatch(
      /2:30\sPM/i,
    );
  });
});
