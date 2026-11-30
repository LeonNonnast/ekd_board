import { readdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
const require = createRequire(
  new URL("../../tools/openapi/package.json", import.meta.url),
);
const { load } = require("js-yaml") as {
  load: (text: string) => Record<string, unknown>;
};
import { messages } from "../src/i18n.ts";
// TRD-004 §7.2. Exceptions are tied to the exact translation path and token.
const terms =
  /\b(?:coverage|KPI|scope|sync|tenant|mandant|sessions?|token|API|endpunkt|endpoint|payload|SoC|kWp|Autarkie(?:grad)?|Eigenverbrauchsquote|Definitionsversion|hash|watermark|backfill|null|NaN|undefined)\b|self-sufficiency rate/gi;
const promises =
  /kostenlos|werbefrei|\bfree\b|ad-free|kein(?:e)? Track(?:ing|er)|no track(?:ing|ers)|in entwicklung|anmeldung folgt|geplant|\bbeta\b|entwurf|coming soon|planned|in development|\bdraft\b/i;
const exceptions: Record<string, RegExp> = {
  "auth.step2": /^API$/i,
  "auth.imageAlt": /^API$/i,
  // Legal wording names the necessary cookie and server-side sign-in records.
  "privacySections.1.text": /^sessions?$/i,
  "privacySections.3.text": /^sessions?$/i,
  "privacySections.4.title": /^sessions?$/i,
  "privacySections.4.text": /^sessions?$/i,
  "privacySections.6.text": /^sessions?$/i,
};
let failures = 0;
function check(value: unknown, path = "") {
  if (typeof value === "string") {
    const key = path.replace(/^(de|en)\./, "");
    const matches = [...value.matchAll(terms)]
      .map((match) => match[0])
      .filter((term) => !exceptions[key]?.test(term));
    if (matches.length || promises.test(value)) {
      console.error(
        `Forbidden copy at ${path}: ${matches.join(", ") || "promise/status label"}`,
      );
      failures++;
    }
  } else if (value && typeof value === "object") {
    for (const [key, child] of Object.entries(value))
      check(child, path ? `${path}.${key}` : key);
  }
}
function paths(value: unknown, prefix = ""): string[] {
  if (typeof value === "string") return [prefix];
  return Object.entries(value as object).flatMap(([key, child]) =>
    paths(child, `${prefix}.${key}`),
  );
}
check(messages);
for (const filename of readdirSync(
  new URL("../../kpi/definitions/", import.meta.url),
)) {
  if (!filename.endsWith(".yaml")) continue;
  const definition = load(
    readFileSync(
      new URL(`../../kpi/definitions/${filename}`, import.meta.url),
      "utf8",
    ),
  );
  for (const key of ["name", "description", "explain"])
    check(definition[key], `${filename}.${key}`);
  const assumptions = definition.assumptions as { description: unknown }[];
  for (const assumption of assumptions)
    check(assumption.description, `${filename}.assumptions`);
}
if (
  JSON.stringify(paths(messages.de).sort()) !==
  JSON.stringify(paths(messages.en).sort())
) {
  console.error("Translation paths differ");
  failures++;
}
if (failures) process.exit(1);
console.log("DE/EN: complete catalogs, forbidden words and promises checked");
