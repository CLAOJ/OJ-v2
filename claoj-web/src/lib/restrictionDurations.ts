import type { RestrictionKind } from '@/lib/restriction';

/** The durations the admin restriction form offers. */
export type DurationPreset = '24h' | '3d' | '7d' | '30d' | 'custom' | 'permanent';

const HOURS: Record<'24h' | '3d' | '7d' | '30d', number> = {
    '24h': 24,
    '3d': 72,
    '7d': 168,
    '30d': 720,
};

/** RFC3339 end for a preset, or null for permanent. */
export function endsAtFor(preset: DurationPreset, now: Date, custom?: Date): string | null {
    if (preset === 'permanent') return null;
    if (preset === 'custom') return custom ? custom.toISOString() : null;
    return new Date(now.getTime() + HOURS[preset] * 3600_000).toISOString();
}

/** 7 days for a partial restriction; a ban defaults to permanent. */
export function defaultPreset(kind: RestrictionKind): DurationPreset {
    return kind === 'full' ? 'permanent' : '7d';
}