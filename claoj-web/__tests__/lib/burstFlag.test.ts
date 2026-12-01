import { formatScore, signalRows, type BurstSignals } from '@/lib/burstFlag';

const t = (key: string) => key;

const signals: BurstSignals = {
    problems: 27,
    lifetime_share: 0.93,
    hardness_jump: true,
    fingerprint_share: 1,
    cascade_indent: 2,
    blank_templates: 0,
};

describe('formatScore', () => {
    it('keeps one decimal', () => {
        expect(formatScore(4)).toBe('4.0');
        expect(formatScore(1.234)).toBe('1.2');
        expect(formatScore(0.05)).toBe('0.1');
    });
});

describe('signalRows', () => {
    it('labels every signal with its human value', () => {
        const rows = signalRows(signals, t);
        expect(rows.map(r => r.key)).toEqual([
            'problems',
            'lifetime_share',
            'hardness_jump',
            'fingerprint_share',
            'cascade_indent',
            'blank_templates',
        ]);
        const value = (key: string) => rows.find(r => r.key === key)!.value;
        expect(value('problems')).toBe('27');
        expect(value('lifetime_share')).toBe('93%');
        expect(value('hardness_jump')).toBe('yes');
        expect(value('fingerprint_share')).toBe('100%');
        expect(value('cascade_indent')).toBe('2');
        expect(value('blank_templates')).toBe('0');
    });

    it('translates a false hardness jump', () => {
        const rows = signalRows({ ...signals, hardness_jump: false }, t);
        expect(rows.find(r => r.key === 'hardness_jump')!.value).toBe('no');
    });
});