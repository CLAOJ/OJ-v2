import { restrictionMessage, type Restriction } from '@/lib/restriction';

// Stand-ins for the vi/en "Restriction" namespaces in src/i18n/*.json.
const en = {
    kinds: { submit: 'Submitting', comment: 'Commenting', full: 'Full access' },
    permanently: 'permanent',
    until: 'until {date}',
    banner: '{kind}: {reason} ({when})',
};
const vi = {
    kinds: { submit: 'Nộp bài', comment: 'Bình luận', full: 'Toàn bộ tài khoản' },
    permanently: 'vĩnh viễn',
    until: 'đến {date}',
    banner: '{kind}: {reason} ({when})',
};

function translator(dict: typeof en) {
    const t = (key: string, values?: Record<string, string | number>) => {
        const template = key.split('.').reduce<unknown>((node, part) => (node as Record<string, unknown>)?.[part], dict);
        if (typeof template !== 'string') throw new Error(`missing ${key}`);
        return template.replace(/\{(\w+)\}/g, (_, name: string) => String(values?.[name] ?? ''));
    };
    return t;
}

const timed: Restriction = {
    id: 1, kind: 'submit', reason: 'AI pastes', ends_at: '2026-12-09T12:00:00Z',
};
const permanent: Restriction = {
    id: 2, kind: 'comment', reason: 'spam', ends_at: null,
};

describe('restrictionMessage', () => {
    it('names the kind, the reason and the end date of a timed restriction', () => {
        const message = restrictionMessage(timed, translator(en), 'en');
        expect(message).toContain('Submitting');
        expect(message).toContain('AI pastes');
        expect(message).toMatch(/until /);
        expect(message).not.toContain('permanent');
    });

    it('says permanent when there is no end date', () => {
        expect(restrictionMessage(permanent, translator(en), 'en')).toBe('Commenting: spam (permanent)');
    });

    it('localises the same rows in Vietnamese', () => {
        expect(restrictionMessage(permanent, translator(vi), 'vi')).toBe('Bình luận: spam (vĩnh viễn)');
        expect(restrictionMessage(timed, translator(vi), 'vi')).toMatch(/^Nộp bài: AI pastes \(đến /);
    });
});