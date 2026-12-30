import dayjs from 'dayjs';
import { formatUnit } from './date';

/**
 * Pure helpers for the public contest pages: times, countdowns, tab parsing and
 * scoreboard CSV. Kept out of the components so they can be unit-tested.
 */

/** How far the server's clock is ahead of this device's, in milliseconds. */
export const clockOffset = (serverNow: string | undefined, received = Date.now()) =>
    serverNow ? Date.parse(serverNow) - received : 0;

/** The time by the server's clock; contests start and end by that one. */
export const serverNow = (clock = 0) => dayjs(Date.now() + clock);

export type ContestTab = 'dashboard' | 'problems' | 'scoreboard' | 'participation' | 'clarifications';

const CONTEST_TABS: ContestTab[] = ['dashboard', 'problems', 'scoreboard', 'participation', 'clarifications'];

/** `?tab=` value → a known tab; anything else (or nothing) is the dashboard. */
export function parseContestTab(value: string | null | undefined): ContestTab {
    return CONTEST_TABS.includes(value as ContestTab) ? (value as ContestTab) : 'dashboard';
}

/**
 * Seconds → zero-padded `HH:MM:SS`, hours accumulating days like v1's
 * `nice_repr(..., 'noday')` (25h reads 25:00:00). Negative/absent → 00:00:00.
 */
export function formatClock(seconds: number | null | undefined): string {
    const total = Math.max(0, Math.floor(Number(seconds) || 0));
    const h = Math.floor(total / 3600);
    const m = Math.floor((total % 3600) / 60);
    const s = total % 60;
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

/** Remaining milliseconds → `[Nd ]Hh Mm Ss`, rounded up so it never shows 0s early. */
export function formatCountdown(ms: number): string {
    const total = Math.max(0, Math.ceil(ms / 1000));
    const d = Math.floor(total / 86400);
    const h = Math.floor((total % 86400) / 3600);
    const m = Math.floor((total % 3600) / 60);
    const s = total % 60;
    const parts: [number, 'day' | 'hour' | 'minute' | 'second'][] = [[h, 'hour'], [m, 'minute'], [s, 'second']];
    if (d > 0) parts.unshift([d, 'day']);
    return parts.map(([n, u]) => formatUnit(n, u)).join(' ');
}

/**
 * `contest.time_limit` is a Django DurationField: microseconds. Whole seconds,
 * or 0 when unset/zero (no per-user window limit).
 */
export function contestTimeLimitSeconds(micros: number | null | undefined): number {
    const us = Number(micros) || 0;
    return us > 0 ? Math.round(us / 1_000_000) : 0;
}

export function contestTagPath(name: string): string {
    return `/contests/tag/${encodeURIComponent(name)}`;
}

/**
 * `?year=&month=` → the month to show. Missing or out-of-range values fall
 * back to the given "today" (v1 /contests/<year>/<month>/ deep links).
 */
export function parseCalendarMonth(
    year: string | null | undefined,
    month: string | null | undefined,
    today: { year: number; month: number }
): { year: number; month: number } {
    const y = Number(year);
    const m = Number(month);
    const validYear = Number.isInteger(y) && y >= 1970 && y <= 2999;
    const validMonth = Number.isInteger(m) && m >= 1 && m <= 12;
    return {
        year: validYear ? y : today.year,
        month: validMonth ? m : today.month,
    };
}

/** Full-score cells per problem column (v1's Total AC row). */
export function countTotalAc(
    rows: { breakdown?: ({ points?: number } | null)[] }[],
    problems: { points: number }[]
): number[] {
    return problems.map((p, i) => rows.filter(r => (r.breakdown?.[i]?.points ?? 0) >= p.points && p.points > 0).length);
}

export interface ScoreboardCsvInput {
    problems: { label: string; points: number }[];
    rows: {
        rank: number;
        username: string;
        display_name?: string;
        organization?: { short_name?: string; name?: string } | null;
        rating?: number | null;
        score: number;
        cumtime: number;
        breakdown?: ({ points?: number; time?: number; submitted?: boolean } | null)[];
    }[];
    includeName: boolean;
    includeOrg: boolean;
}

/**
 * Quoted RFC-4180 cell. Excel/LibreOffice still evaluate a quoted cell that
 * starts with =, +, - or @ (or a tab), so string cells with those prefixes get
 * a leading apostrophe; usernames and display names are user-controlled.
 */
function csvCell(value: string | number): string {
    let text = String(value).replace(/[\r\n]+/g, ' ');
    if (typeof value === 'string' && /^[=+\-@\t]/.test(text)) {
        text = `'${text}`;
    }
    return `"${text.replace(/"/g, '""')}"`;
}

/** The scoreboard's current view (same toggles), as RFC-4180 CSV text. */
export function buildScoreboardCsv(input: ScoreboardCsvInput): string {
    const header = ['Rank', 'Username'];
    if (input.includeName) header.push('Name');
    if (input.includeOrg) header.push('Organization');
    header.push('Rating', 'Total', ...input.problems.map(p => p.label), 'Window');

    const lines = [header.map(csvCell).join(',')];
    for (const row of input.rows) {
        const cells: (string | number)[] = [row.rank, row.username];
        if (input.includeName) cells.push(row.display_name || row.username);
        if (input.includeOrg) cells.push(row.organization?.short_name || row.organization?.name || '');
        cells.push(row.rating ?? '');
        cells.push(row.score);
        input.problems.forEach((_, i) => {
            const cell = row.breakdown?.[i];
            if (!cell) {
                cells.push('');
                return;
            }
            if (cell.submitted) {
                cells.push('Submitted');
                return;
            }
            cells.push(cell.time != null ? `${cell.points ?? 0} ${formatClock(cell.time)}` : String(cell.points ?? 0));
        });
        cells.push(formatClock(row.cumtime));
        lines.push(cells.map(csvCell).join(','));
    }
    return lines.join('\n');
}