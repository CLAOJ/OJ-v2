import { formatLimitSeconds } from '@/lib/utils';

// A missing number must not throw.
describe('language limit formatting', () => {
    it('formats seconds with two decimals', () => {
        expect(formatLimitSeconds(1.5)).toBe('1.50s');
        expect(formatLimitSeconds(0.001)).toBe('0.00s');
    });

    it('returns null for missing or non-numeric values', () => {
        expect(formatLimitSeconds(undefined)).toBeNull();
        expect(formatLimitSeconds(null)).toBeNull();
        expect(formatLimitSeconds(Number.NaN)).toBeNull();
    });
});