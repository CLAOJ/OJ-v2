type Translate = {
    (key: string, values?: Record<string, string | number>): string;
    has: (key: string) => boolean;
};

const PARTIAL = /^partial: (\d+) of (\d+) chunks failed(?:; ([\s\S]*))?$/;

/**
 * Translates a backend review/problem note. `base` is the message path holding the
 * note keys. A note may carry detail after "kind: "; "partial: N of M chunks failed; …"
 * is a prefix. Unknown notes are returned raw.
 */
export function noteText(t: Translate, base: string, note: string | undefined | null): string | null {
    if (!note) return null;
    const p = PARTIAL.exec(note);
    if (p && t.has(`${base}.partial`)) {
        return `${t(`${base}.partial`, { n: p[1], m: p[2] })}${p[3] ? `: ${p[3]}` : ''}`;
    }
    const [kind, ...detail] = note.split(': ');
    return t.has(`${base}.${kind}`) ? `${t(`${base}.${kind}`)}${detail.length ? `: ${detail.join(': ')}` : ''}` : note;
}
