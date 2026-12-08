import { formatRarity, isRare, toRoman } from '@/lib/achievements';

test('formatRarity keeps one decimal and rounds a tiny share up to 0.01%, never 0', () => {
    expect(formatRarity(4.21)).toBe('4.2%');
    expect(formatRarity(0.04)).toBe('0.04%');
    expect(formatRarity(100 / 3000)).toBe('0.04%');
    expect(formatRarity(0.001)).toBe('0.01%');
    expect(formatRarity(100)).toBe('100.0%');
    expect(formatRarity(0)).toBe('0.0%');
});

test('isRare is strictly below 5 percent', () => {
    expect(isRare(4.9)).toBe(true);
    expect(isRare(5)).toBe(false);
});

test('toRoman numbers levels I to V', () => {
    expect(toRoman(1)).toBe('I');
    expect(toRoman(4)).toBe('IV');
    expect(toRoman(5)).toBe('V');
});