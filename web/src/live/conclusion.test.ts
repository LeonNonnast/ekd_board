import { expect, it } from "vitest";
import { createI18n } from "vue-i18n";
import { messages } from "../i18n";
import { conclusionText, type Conclusion } from "./conclusion";

for (const locale of ["de", "en"] as const) {
  it(`uses only API sentence values in ${locale}`, () => {
    const { t } = createI18n({ legacy: false, locale, messages }).global;
    for (const key of [
      "history.energy",
      "history.energyPartial",
      "history.notFromGrid",
    ] as const) {
      const conclusion: Conclusion = {
        key,
        values:
          key === "history.notFromGrid"
            ? { percent: 73.2 }
            : { solar: 19.3, imported: 7.4 },
      };
      const sentence = conclusionText(conclusion, locale, t);
      for (const value of Object.values(conclusion.values)) {
        expect(sentence).toContain(
          new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(
            value,
          ),
        );
      }
      if (key === "history.notFromGrid") {
        expect(sentence).not.toContain(locale === "de" ? "26,8" : "26.8");
      }
    }
    expect(conclusionText(undefined, locale, t)).toBe("");
    expect(
      conclusionText({ key: "history.unavailable", values: {} }, locale, t),
    ).toBe("");
  });
}
