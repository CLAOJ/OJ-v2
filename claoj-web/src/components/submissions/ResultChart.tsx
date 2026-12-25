'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { buildSubmissionListParams, type SubmissionListQuery } from '@/lib/submissionFilters';
import { Skeleton } from '@/components/ui/Skeleton';
import { cn } from '@/lib/utils';

export type Category = 'AC' | 'TLE' | 'WA' | 'CE' | 'ERR';

// v1's five chart buckets (get_result_data). Slice order keeps similar hues
// apart: green, yellow, red, grey, orange. Every other verdict (RTE, MLE, OLE,
// IR, AB, IE, ...) is "other errors", so the slices always add up to the total.
export const CATEGORIES: Category[] = ['AC', 'TLE', 'WA', 'CE', 'ERR'];

// The verdict badge hues, re-stepped per theme so neighbouring slices stay
// apart for colour-blind readers (checked with the dataviz palette validator).
// Literal class strings: Tailwind only generates classes it can see.
export const COLORS: Record<Category, { fill: string; stroke: string; bg: string }> = {
    AC: { fill: 'fill-[#047857] dark:fill-[#059669]', stroke: 'stroke-[#047857] dark:stroke-[#059669]', bg: 'bg-[#047857] dark:bg-[#059669]' },
    TLE: { fill: 'fill-[#ca8a04]', stroke: 'stroke-[#ca8a04]', bg: 'bg-[#ca8a04]' },
    WA: { fill: 'fill-[#b91c1c] dark:fill-[#dc2626]', stroke: 'stroke-[#b91c1c] dark:stroke-[#dc2626]', bg: 'bg-[#b91c1c] dark:bg-[#dc2626]' },
    CE: { fill: 'fill-[#a1a1aa] dark:fill-[#8b8b94]', stroke: 'stroke-[#a1a1aa] dark:stroke-[#8b8b94]', bg: 'bg-[#a1a1aa] dark:bg-[#8b8b94]' },
    ERR: { fill: 'fill-[#f97316] dark:fill-[#ea580c]', stroke: 'stroke-[#f97316] dark:stroke-[#ea580c]', bg: 'bg-[#f97316] dark:bg-[#ea580c]' },
};

/** The same hues as CSS variables, for charts that take a colour string. */
export const COLOR_VARS = '[--v-AC:#047857] dark:[--v-AC:#059669] [--v-TLE:#ca8a04] [--v-WA:#b91c1c] dark:[--v-WA:#dc2626] [--v-CE:#a1a1aa] dark:[--v-CE:#8b8b94] [--v-ERR:#f97316] dark:[--v-ERR:#ea580c]';

/** Folds verdict counts into the five chart buckets. */
export function countByCategory(rows: Iterable<[string, number]>): Record<Category, number> {
    const counts: Record<Category, number> = { AC: 0, TLE: 0, WA: 0, CE: 0, ERR: 0 };
    for (const [result, count] of rows) {
        counts[(CATEGORIES as string[]).includes(result) ? result as Category : 'ERR'] += count;
    }
    return counts;
}

const SIZE = 168;
const OUTER = 80;
const INNER = 52;
const C = SIZE / 2;

function point(radius: number, angle: number): string {
    return `${C + radius * Math.cos(angle)} ${C + radius * Math.sin(angle)}`;
}

/** A donut slice from `start` to `end` (radians, clockwise from 12 o'clock). */
function slicePath(start: number, end: number): string {
    const a0 = start - Math.PI / 2;
    const a1 = end - Math.PI / 2;
    const large = end - start > Math.PI ? 1 : 0;
    return [
        `M ${point(OUTER, a0)}`,
        `A ${OUTER} ${OUTER} 0 ${large} 1 ${point(OUTER, a1)}`,
        `L ${point(INNER, a1)}`,
        `A ${INNER} ${INNER} 0 ${large} 0 ${point(INNER, a0)}`,
        'Z',
    ].join(' ');
}

type StatsResponse = { data: { result: string; count: number }[]; total: number };

/**
 * v1's submission statistics pie: the verdict split of the graded submissions
 * in `filters` (the page passes only the problem and contest, so the list's
 * own filters leave it alone). No legend: hovering or focusing a slice shows
 * its share, name and count.
 */
export default function ResultChart({ filters }: {
    filters: Pick<SubmissionListQuery, 'user' | 'problem' | 'languages' | 'organization' | 'contest'>;
}) {
    const t = useTranslations('Submissions');
    const [active, setActive] = useState<Category | null>(null);

    // Under the 'submissions' key, so the list's live refresh redraws it too.
    const { data, isLoading } = useQuery({
        queryKey: ['submissions', 'stats', filters.user, filters.problem, filters.languages, filters.organization, filters.contest],
        queryFn: async () => (await api.get<StatsResponse>('/submissions/stats', {
            params: buildSubmissionListParams(filters),
        })).data,
    });

    const counts = countByCategory((data?.data ?? []).map(row => [row.result, row.count]));
    const total = data?.total ?? 0;
    const name = (c: Category) => (c === 'ERR' ? t('statsOtherErrors') : t(`status.${c}`));
    const share = (n: number) => (total ? `${((n / total) * 100).toFixed(1)}%` : '0%');

    // Each slice starts where the previous one ended.
    const slices = CATEGORIES.filter(c => counts[c] > 0).reduce<{ category: Category; start: number; end: number }[]>(
        (acc, c) => {
            const start = acc.length ? acc[acc.length - 1].end : 0;
            return [...acc, { category: c, start, end: start + (counts[c] / total) * Math.PI * 2 }];
        },
        [],
    );
    const focus = active && counts[active] > 0 ? active : null;

    return (
        // h-full: as tall as the filter box beside it, with the ring centred.
        <section className="flex h-full flex-col gap-4 rounded-md bg-card border shadow-sm p-5" aria-labelledby="result-chart-title">
            <h2 id="result-chart-title" className="text-sm font-semibold">{t('statsTitle')}</h2>

            {isLoading ? (
                <div className="flex flex-1 items-center justify-center"><Skeleton className="size-[168px] rounded-full" /></div>
            ) : total === 0 ? (
                <p className="flex flex-1 items-center justify-center text-center text-sm text-muted-foreground">{t('statsEmpty')}</p>
            ) : (
                <div className="flex flex-1 items-center justify-center">
                    <svg
                        width={SIZE}
                        height={SIZE}
                        viewBox={`0 0 ${SIZE} ${SIZE}`}
                        role="img"
                        aria-label={CATEGORIES.filter(c => counts[c] > 0).map(c => `${name(c)} ${share(counts[c])}`).join(', ')}
                        className="shrink-0"
                    >
                        {slices.length === 1 ? (
                            // One bucket only: a full ring, with the same hover readout.
                            <circle cx={C} cy={C} r={(OUTER + INNER) / 2} strokeWidth={OUTER - INNER}
                                className={cn('fill-none', COLORS[slices[0].category].stroke)}
                                tabIndex={0}
                                aria-label={`${name(slices[0].category)}: ${total} (100%)`}
                                onMouseEnter={() => setActive(slices[0].category)}
                                onMouseLeave={() => setActive(null)}
                                onFocus={() => setActive(slices[0].category)}
                                onBlur={() => setActive(null)}
                                style={{ outline: 'none' }}
                            >
                                <title>{`${name(slices[0].category)}: ${total} (100%)`}</title>
                            </circle>
                        ) : slices.map(s => (
                            <path
                                key={s.category}
                                d={slicePath(s.start, s.end)}
                                // A 2px surface gap between slices.
                                className={cn(COLORS[s.category].fill, 'stroke-card transition-opacity', focus && focus !== s.category && 'opacity-30')}
                                strokeWidth={2}
                                strokeLinejoin="round"
                                // Focusable, so keyboard users get the same readout.
                                tabIndex={0}
                                aria-label={`${name(s.category)}: ${counts[s.category]} (${share(counts[s.category])})`}
                                onMouseEnter={() => setActive(s.category)}
                                onMouseLeave={() => setActive(null)}
                                onFocus={() => setActive(s.category)}
                                onBlur={() => setActive(null)}
                                style={{ outline: 'none' }}
                            >
                                <title>{`${name(s.category)}: ${counts[s.category]} (${share(counts[s.category])})${s.category === 'ERR' ? `\n${t('statsOtherHint')}` : ''}`}</title>
                            </path>
                        ))}
                        {/* No legend: the hovered slice's share, name and count, else the total, in the hole. */}
                        <text x={C} y={C - 2} textAnchor="middle" className="fill-foreground text-xl font-semibold tabular-nums">
                            {focus ? share(counts[focus]) : total.toLocaleString()}
                        </text>
                        <text x={C} y={C + 16} textAnchor="middle" className="fill-muted-foreground text-[11px] tabular-nums">
                            {focus ? `${counts[focus].toLocaleString()} ${focus === 'ERR' ? t('statsOtherErrors') : focus}` : t('statsSubmissions')}
                        </text>
                    </svg>
                </div>
            )}
        </section>
    );
}
