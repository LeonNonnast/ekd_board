import { describe, expect, it } from "vitest";
import { anchor, shift, validDate } from "./period";
describe("local calendar navigation", () => {
  it("uses Monday and calendar months across year boundaries", () => {
    expect(anchor("2026-01-01", "week")).toBe("2025-12-29");
    expect(shift("2026-03-31", "month", -1)).toBe("2026-02-01");
    expect(shift("2026-12-31", "year", 1)).toBe("2027-01-01");
  });
  it("moves one local date over both clock changes and clamps leap anniversaries", () => {
    expect(shift("2026-03-29", "day", 1)).toBe("2026-03-30");
    expect(shift("2026-10-25", "day", 1)).toBe("2026-10-26");
    expect(shift("2024-02-29", "day", -1, true)).toBe("2023-02-28");
  });
  it("rejects malformed, overflowing and out-of-range query dates", () => {
    for (const date of [
      "2026-02-29",
      "2026-13-01",
      "2026-3-01",
      "1999-01-01",
      null,
      ["2026-01-01"],
    ])
      expect(validDate(date)).toBe(false);
    expect(validDate("2024-02-29")).toBe(true);
  });
});
