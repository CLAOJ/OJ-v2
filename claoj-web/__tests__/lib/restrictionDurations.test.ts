import { defaultPreset, endsAtFor } from '@/lib/restrictionDurations';

const now = new Date('2026-12-02T12:00:00Z');

describe('endsAtFor', () => {
    const hours = (n: number) => new Date(now.getTime() + n * 3600_000).toISOString();

    it.each([
        ['24h', 24],
        ['3d', 72],
        ['7d', 168],
        ['30d', 720],
    ] as const)('maps %s to that many hours from now', (preset, n) => {
        expect(endsAtFor(preset, now)).toBe(hours(n));
    });

    it('returns the chosen date for a custom end', () => {
        const custom = new Date('2027-01-15T00:00:00Z');
        expect(endsAtFor('custom', now, custom)).toBe(custom.toISOString());
    });

    it('returns null for a permanent restriction', () => {
        expect(endsAtFor('permanent', now)).toBeNull();
    });
});

describe('defaultPreset', () => {
    it('is permanent for a full ban and 7 days otherwise', () => {
        expect(defaultPreset('full')).toBe('permanent');
        expect(defaultPreset('submit')).toBe('7d');
        expect(defaultPreset('comment')).toBe('7d');
    });
});