/** The options of a checker or interactor: JSON text, as it is stored, which the fields read and write. */
export type Args = Record<string, unknown>;

export interface ProgramLanguage {
    key: string;
    name: string;
    extensions: string[];
    interactor_only?: boolean;
}
export interface GradingOptions {
    languages: ProgramLanguage[];
    kinds: string[];
    interactor_kinds: string[];
}

/** The checker types (claoj/problemdata/grading.go) as the setter finds them. */
export const CHECKER_GROUPS = {
    builtin: ['standard', 'rstripped', 'linecount', 'identical', 'sorted', 'unordered', 'easy'],
    real: ['floats', 'floatsabs', 'floatsrel'],
    own: ['bridged'],
} as const;

/** The options that have a field, by checker type, with what the judge takes when nothing is set. */
export const FIELDS: Record<string, Args> = {
    floats: { precision: 6 },
    floatsabs: { precision: 6 },
    floatsrel: { precision: 6 },
    sorted: { split_on: 'lines' },
    identical: { pe_allowed: true },
    rstripped: { filter_new_line: false },
    bridged: { lang: 'CPP17', type: 'default' },
};
export const MAX_PRECISION = 18;

/** null for text that is no JSON object. */
export function parseArgs(text: string): Args | null {
    if (!text.trim()) return {};
    try {
        const value: unknown = JSON.parse(text);
        if (value === null) return {};
        return typeof value === 'object' && !Array.isArray(value) ? value as Args : null;
    } catch {
        return null;
    }
}

const same = (a: Args, b: Args) => {
    const sorted = (o: Args) => JSON.stringify(Object.entries(o).sort(([x], [y]) => x < y ? -1 : 1));
    return sorted(a) === sorted(b);
};

/**
 * The text with one option set, or taken out with undefined. What ends up as it was
 * saved is the saved text, byte for byte; a default that was not saved is left out.
 */
export function setOption(text: string, name: string, value: unknown, saved: string, standard?: unknown): string {
    const args = parseArgs(text);
    if (!args) return text;
    const before = parseArgs(saved) ?? {};
    const next = { ...args, [name]: value };
    if (value === undefined || (value === standard && !(name in before))) delete next[name];
    if (same(next, before)) return saved;
    return Object.keys(next).length ? JSON.stringify(next) : '';
}

/** What a checker type that was not open yet starts with: the options that it takes too. */
export function carryOver(text: string, to: string): string {
    const args = parseArgs(text) ?? {};
    const kept = Object.entries(args).filter(([name]) => name in (FIELDS[to] ?? {}));
    return kept.length ? JSON.stringify(Object.fromEntries(kept)) : '';
}

/** The options that no field stands for. */
export const otherOptions = (args: Args, fields: Args = {}) => Object.keys(args).filter(name => !(name in fields));

export const extensionOf = (file: string) => /\.[^./\\]+$/.exec(file.toLowerCase())?.[0] ?? '';

/** The languages a file can be in; without a file, or with one that says nothing, all of them. */
export function languagesFor(file: string, languages: ProgramLanguage[], interactor: boolean): ProgramLanguage[] {
    const usable = languages.filter(l => interactor || !l.interactor_only);
    const fitting = usable.filter(l => l.extensions.includes(extensionOf(file)));
    return fitting.length ? fitting : usable;
}
