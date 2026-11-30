import { ratingBands } from '@/lib/utils';

// The profile chart paints one band per rating tier, so it needs both edges of
// every tier: 0 → first boundary → … → unbounded.
describe('ratingBands', () => {
    const bands = ratingBands();

    it('has one band per tier', () => {
        expect(bands).toHaveLength(10); // RATING_VALUES.length + 1
    });

    it('starts at 0 and uses the v1 tier boundaries', () => {
        expect(bands[0].from).toBe(0);
        expect(bands[3]).toMatchObject({ from: 1600, to: 1900 });
        expect(bands[4]).toMatchObject({ from: 1900, title: 'Candidate Master' });
    });

    it('leaves the top band unbounded', () => {
        expect(bands[bands.length - 1].to).toBeNull();
    });

    it('is contiguous', () => {
        for (let i = 0; i < bands.length - 1; i++) {
            expect(bands[i].to).toBe(bands[i + 1].from);
        }
    });

    it('gives every band a hex fill and a title', () => {
        for (const band of bands) {
            expect(band.fill).toMatch(/^#[0-9a-f]{6}$/i);
            expect(band.title).not.toBe('');
        }
    });
});