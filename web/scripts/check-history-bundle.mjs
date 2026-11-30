import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { posix } from "node:path";
import { gzipSync } from "node:zlib";
const root = new URL("../../internal/webembed/dist/", import.meta.url);
const read = (path) => readFileSync(new URL(path, root), "utf8");
const entry = read("index.html").match(
  /<script[^>]+src="\/(assets\/[^"]+\.js)"/,
)?.[1];
assert(entry, "Built HTML must reference its startup script");
const startup = new Set();
function visit(path) {
  if (startup.has(path)) return;
  startup.add(path);
  for (const match of read(path).matchAll(
    /(?:from|import)\s*["'](\.\/[^"']+\.js)["']/g,
  )) {
    visit(posix.normalize(posix.join(posix.dirname(path), match[1])));
  }
}
visit(entry);
// This is ECharts' runtime instance marker in the pinned 6.1.0 package.
const charts = readdirSync(new URL("assets/", root)).filter(
  (name) =>
    name.endsWith(".js") &&
    read("assets/" + name).includes("echarts_instance_"),
);
assert(charts.length > 0, "ECharts must be present in a separate route chunk");
for (const name of charts) {
  assert(
    !startup.has("assets/" + name),
    "ECharts leaked into static startup imports",
  );
  assert(
    !read("sw.js").includes("/assets/" + name),
    "Service worker must not preload ECharts",
  );
  const bytes = readFileSync(new URL("assets/" + name, root));
  console.log(
    `${name}: ${bytes.length} bytes, gzip ${gzipSync(bytes).length} bytes; outside startup and public precache`,
  );
}
const bytes = readFileSync(new URL(entry, root));
console.log(
  `Startup: ${bytes.length} bytes, gzip ${gzipSync(bytes).length} bytes`,
);
