import { readFileSync } from 'node:fs';
import { IntlMessageFormat } from 'intl-messageformat'; // of next-intl

const load = (p) => JSON.parse(readFileSync(new URL(p, import.meta.url), 'utf8'));
const flatten = (obj, prefix = '') =>
    Object.entries(obj).flatMap(([k, v]) =>
        typeof v === 'object' && v !== null ? flatten(v, `${prefix}${k}.`) : [`${prefix}${k}`]);

const en = new Set(flatten(load('../src/i18n/en.json')));
const vi = new Set(flatten(load('../src/i18n/vi.json')));
const missingInEn = [...vi].filter(k => !en.has(k));
const missingInVi = [...en].filter(k => !vi.has(k));

if (missingInEn.length || missingInVi.length) {
    if (missingInEn.length) console.error(`Missing in en.json (${missingInEn.length}):\n  ` + missingInEn.join('\n  '));
    if (missingInVi.length) console.error(`Missing in vi.json (${missingInVi.length}):\n  ` + missingInVi.join('\n  '));
    process.exit(1);
}

// A message that cannot be parsed, such as one with an unquoted {"a": 1}, shows as its key.
const unreadable = [];
const parse = (locale, obj, prefix = '') => {
    for (const [k, v] of Object.entries(obj)) {
        if (typeof v === 'object' && v !== null) parse(locale, v, `${prefix}${k}.`);
        else if (typeof v === 'string') {
            try { new IntlMessageFormat(v, locale); } catch (e) { unreadable.push(`${locale}: ${prefix}${k} (${e.message.split('\n')[0]})`); }
        }
    }
};
for (const locale of ['en', 'vi']) parse(locale, load(`../src/i18n/${locale}.json`));
if (unreadable.length) {
    console.error(`Unreadable messages (${unreadable.length}):\n  ` + unreadable.join('\n  '));
    process.exit(1);
}
console.log(`i18n OK: ${en.size} keys in both locales.`);
