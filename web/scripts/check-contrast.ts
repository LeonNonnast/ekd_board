import { readFileSync, writeFileSync } from 'node:fs';
import { format } from 'prettier';
const tokens = JSON.parse(readFileSync(new URL('../src/components/app/tokens.json', import.meta.url), 'utf8')) as Record<string, Record<string, string>>;
function luminance(hex: string) {
  const rgb = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255).map(v => v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4);
  return rgb[0]! * .2126 + rgb[1]! * .7152 + rgb[2]! * .0722;
}
let css = '/* Generated from tokens.json by lint:contrast. */\n';
for (const theme of ['light', 'dark']) {
  const values = tokens[theme]!;
  for (const role of ['text', 'muted', 'solar', 'battery', 'grid', 'consumption']) {
    for (const surface of ['background', 'panel']) {
      const a = luminance(values[role]!), b = luminance(values[surface]!);
      const ratio = (Math.max(a, b) + .05) / (Math.min(a, b) + .05);
      const required = ['text', 'muted'].includes(role) ? 4.5 : 3;
      if (ratio < required) throw new Error(`${theme}/${role}/${surface}: ${ratio.toFixed(2)} < ${required}`);
    }
  }
  const declarations = Object.entries(values).map(([role, hex]) => `--app-${role}:${hex};`).join('') + `color-scheme:${theme};`;
  css += `[data-theme="${theme}"]{${declarations}}\n`;
  css += theme === 'light' ? `[data-theme="auto"]{${declarations}}\n` : `@media(prefers-color-scheme:dark){[data-theme="auto"]{${declarations}}}\n`;
}
css += ':root{' + Object.entries(tokens.patterns!).map(([role, dash]) => `--pattern-${role}:${dash};`).join('') + '}\n';
css = await format(css, { parser: 'css' });
const target = new URL('../src/components/app/tokens.css', import.meta.url);
if (process.argv.includes('--write')) writeFileSync(target, css);
else if (readFileSync(target, 'utf8') !== css) throw new Error('Run lint:contrast -- --write to regenerate tokens.css');
console.log('Contrast: text ≥ 4.5:1, graphics ≥ 3:1 on both surfaces in both themes; CSS matches tokens.');
