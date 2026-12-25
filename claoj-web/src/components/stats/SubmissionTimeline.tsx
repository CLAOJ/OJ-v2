'use client';

import { useState, type FormEvent } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import dayjs from 'dayjs';
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import api from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Skeleton } from '@/components/ui/Skeleton';
import { CATEGORIES, COLORS, COLOR_VARS, countByCategory, type Category } from '@/components/submissions/ResultChart';

const GROUPS = ['day', 'week', 'month'] as const;
type Group = typeof GROUPS[number];

interface Timeline {
    from: string;
    to: string;
    group: Group;
    buckets: { date: string; results: Record<string, number> }[];
    by_language: { language: string; count: number; ac_count: number }[];
}

type Row = Record<Category, number> & { date: string; total: number };

const PRESETS = [7, 30, 90, 365, 'all'] as const;
type Preset = typeof PRESETS[number];

/** Today in Vietnam, where the API draws its day boundary. */
const today = () => new Date(Date.now() + 7 * 3600_000).toISOString().slice(0, 10);

const presetFrom = (preset: Preset) =>
    preset === 'all' ? undefined : dayjs(today()).subtract(preset - 1, 'day').format('YYYY-MM-DD');

const percent = (part: number, total: number) => (total ? (part * 100 / total).toFixed(1) : '0');

function Segmented({ label, children }: { label: string; children: React.ReactNode }) {
    return <div role="group" aria-label={label} className="inline-flex flex-wrap gap-1 rounded-md border p-1">{children}</div>;
}

function Segment({ active, ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { active: boolean }) {
    return (
        <button
            type="button"
            aria-pressed={active}
            className={cn(
                'min-h-10 rounded px-3 text-sm font-medium transition-colors sm:min-h-8 disabled:cursor-not-allowed disabled:opacity-40',
                active ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-muted hover:text-foreground',
            )}
            {...props}
        />
    );
}

/** Submissions per day, week or month, with the verdict and language split of the chosen range. */
export default function SubmissionTimeline() {
    const t = useTranslations('stats');
    const tSub = useTranslations('Submissions');
    const [preset, setPreset] = useState<Preset | null>(30);
    const [range, setRange] = useState<{ from?: string; to?: string }>(() => ({ from: presetFrom(30) }));
    // Unset lets the API pick what suits the range.
    const [group, setGroup] = useState<Group>();

    const { data, error, isFetching, refetch } = useQuery({
        queryKey: ['stats', 'timeline', range.from, range.to, group],
        queryFn: async () => (await api.get<Timeline>('/stats/submissions/timeline', { params: { ...range, group } })).data,
        placeholderData: keepPreviousData,
        staleTime: 60_000,
    });

    const applyCustom = (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const form = new FormData(e.currentTarget);
        const [from, to] = [String(form.get('from')), String(form.get('to'))].sort();
        setPreset(null);
        setRange({ from, to });
        setGroup(undefined);
    };

    const name = (c: Category) => (c === 'ERR' ? tSub('statsOtherErrors') : tSub(`status.${c}`));
    const bucketLabel = (date: string) => {
        if (data?.group === 'month') return dayjs(date).format('MM/YYYY');
        const day = dayjs(date).format('DD/MM/YYYY');
        return data?.group === 'week' ? t('timeline_week_of', { date: day }) : day;
    };

    const rows: Row[] = (data?.buckets ?? []).map(b => {
        const counts = countByCategory(Object.entries(b.results));
        return { ...counts, date: b.date, total: CATEGORIES.reduce((n, c) => n + counts[c], 0) };
    });
    const totals = countByCategory(rows.flatMap(r => CATEGORIES.map((c): [string, number] => [c, r[c]])));
    const total = rows.reduce((n, r) => n + r.total, 0);
    const tooLongForDays = !!data && dayjs(data.to).diff(data.from, 'day') + 1 > 366;
    const languages = data?.by_language.slice(0, 10) ?? [];

    return (
        <section aria-labelledby="timeline-title" className="space-y-4">
            <h2 id="timeline-title" className="text-xl font-semibold">{t('timeline_title')}</h2>

            <div className="flex flex-wrap items-end gap-x-6 gap-y-3">
                <Segmented label={t('timeline_range')}>
                    {PRESETS.map(p => (
                        <Segment key={p} active={preset === p} onClick={() => {
                            setPreset(p);
                            setRange({ from: presetFrom(p) });
                            setGroup(undefined);
                        }}>
                            {p === 'all' ? t('timeline_all') : t('timeline_last_days', { days: p })}
                        </Segment>
                    ))}
                </Segmented>

                {/* Keyed, so the inputs follow the range that is on screen. */}
                <form key={`${data?.from}-${data?.to}`} onSubmit={applyCustom} className="grid w-full grid-cols-2 items-end gap-2 sm:flex sm:w-auto">
                    {(['from', 'to'] as const).map(field => (
                        <label key={field} className="min-w-0 space-y-1 text-xs text-muted-foreground">
                            <span className="block">{t(`timeline_${field}`)}</span>
                            <Input type="date" name={field} required min="2000-01-01" max={today()} defaultValue={data?.[field]} className="text-foreground" />
                        </label>
                    ))}
                    <Button type="submit" variant="outline" className="max-sm:col-span-2">{t('timeline_apply')}</Button>
                </form>

                <Segmented label={t('timeline_group')}>
                    {GROUPS.map(g => {
                        const blocked = g === 'day' && tooLongForDays;
                        return (
                            <Segment key={g} active={(group ?? data?.group) === g} disabled={blocked}
                                title={blocked ? t('timeline_day_limit') : undefined} onClick={() => setGroup(g)}>
                                {t(`timeline_${g}`)}
                            </Segment>
                        );
                    })}
                </Segmented>
            </div>

            {error ? (
                <ErrorState message={apiErrorMessage(error, t('timeline_error'))} onRetry={() => refetch()} />
            ) : !data ? (
                <Skeleton className="h-96 w-full rounded-md" />
            ) : (
                <div className={cn('space-y-4 transition-opacity', isFetching && 'opacity-60')} aria-busy={isFetching}>
                    <div className="rounded-lg border bg-card p-4 sm:p-6">
                        <div className="mb-4 flex flex-wrap items-baseline justify-between gap-x-6 gap-y-2">
                            <p className="font-semibold tabular-nums">
                                {t('timeline_summary', { count: total.toLocaleString(), rate: percent(totals.AC, total) })}
                            </p>
                            <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                                {CATEGORIES.map(c => (
                                    <li key={c} className="inline-flex items-center gap-1.5">
                                        <span aria-hidden className={cn('size-2.5 rounded-sm', COLORS[c].bg)} />
                                        {name(c)}
                                    </li>
                                ))}
                            </ul>
                        </div>

                        {total === 0 ? (
                            <p className="flex h-64 items-center justify-center text-center text-muted-foreground">{t('timeline_empty')}</p>
                        ) : (
                            <div className={cn('h-64 w-full sm:h-80', COLOR_VARS)}>
                                <ResponsiveContainer width="100%" height="100%">
                                    <BarChart data={rows} margin={{ top: 8, right: 8, left: 0, bottom: 0 }} maxBarSize={24}>
                                        <CartesianGrid vertical={false} stroke="hsl(var(--border))" />
                                        <XAxis dataKey="date" axisLine={false} tickLine={false} minTickGap={24}
                                            tick={{ fontSize: 12, fill: 'hsl(var(--muted-foreground))' }}
                                            tickFormatter={(d: string) => dayjs(d).format(data.group === 'month' ? 'MM/YY' : 'DD/MM')} />
                                        <YAxis axisLine={false} tickLine={false} allowDecimals={false} width={48}
                                            tick={{ fontSize: 12, fill: 'hsl(var(--muted-foreground))' }}
                                            tickFormatter={(n: number) => n.toLocaleString()} />
                                        <Tooltip
                                            cursor={{ fill: 'hsl(var(--muted))', opacity: 0.6 }}
                                            content={({ active, payload }) => {
                                                const row = payload?.[0]?.payload as Row | undefined;
                                                if (!active || !row) return null;
                                                return (
                                                    <div className="rounded-md border bg-popover p-3 text-sm shadow-lg">
                                                        <p className="mb-1 font-semibold">{bucketLabel(row.date)}</p>
                                                        {CATEGORIES.map(c => (
                                                            <p key={c} className="flex items-center gap-2">
                                                                <span aria-hidden className={cn('h-0.5 w-3', COLORS[c].bg)} />
                                                                <span className="font-semibold tabular-nums">{row[c].toLocaleString()}</span>
                                                                <span className="text-muted-foreground">{name(c)}</span>
                                                            </p>
                                                        ))}
                                                        <p className="mt-1 border-t pt-1 font-semibold tabular-nums">{t('timeline_total')}: {row.total.toLocaleString()}</p>
                                                    </div>
                                                );
                                            }}
                                        />
                                        {CATEGORIES.map(c => (
                                            <Bar key={c} dataKey={c} stackId="results" fill={`var(--v-${c})`} isAnimationActive={false}
                                                // The surface-coloured gap between segments; dense charts have no room for it.
                                                stroke="hsl(var(--card))" strokeWidth={rows.length > 62 ? 0 : 1} />
                                        ))}
                                    </BarChart>
                                </ResponsiveContainer>
                            </div>
                        )}

                        {total > 0 && (
                            <details className="mt-4 text-sm">
                                <summary className="cursor-pointer py-1 text-muted-foreground hover:text-foreground">{t('timeline_table')}</summary>
                                <div className="mt-2 max-h-80 overflow-auto">
                                    <table className="w-full text-right tabular-nums">
                                        <thead className="sticky top-0 bg-card">
                                            <tr className="border-b">
                                                <th scope="col" className="py-2 pr-4 text-left">{t('timeline_time')}</th>
                                                {CATEGORIES.map(c => <th key={c} scope="col" className="px-2 py-2" title={name(c)}>{c === 'ERR' ? tSub('statsOtherErrors') : c}</th>)}
                                                <th scope="col" className="py-2 pl-2">{t('timeline_total')}</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {rows.map(r => (
                                                <tr key={r.date} className="border-b last:border-0">
                                                    <th scope="row" className="whitespace-nowrap py-1.5 pr-4 text-left font-normal">{bucketLabel(r.date)}</th>
                                                    {CATEGORIES.map(c => <td key={c} className="px-2">{r[c].toLocaleString()}</td>)}
                                                    <td className="pl-2 font-semibold">{r.total.toLocaleString()}</td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            </details>
                        )}
                    </div>

                    {total > 0 && (
                        <div className="grid gap-4 lg:grid-cols-2">
                            <div className="rounded-lg border bg-card p-4 sm:p-6">
                                <h3 className="mb-3 font-semibold">{t('submissions_by_result')}</h3>
                                <ul className="space-y-3">
                                    {CATEGORIES.map(c => (
                                        <Share key={c} label={name(c)} count={totals[c]} max={total} note={`${percent(totals[c], total)}%`} bar={COLORS[c].bg} />
                                    ))}
                                </ul>
                            </div>
                            <div className="rounded-lg border bg-card p-4 sm:p-6">
                                <h3 className="mb-3 font-semibold">{t('submissions_by_language')}</h3>
                                <ul className="space-y-3">
                                    {languages.map(l => (
                                        <Share key={l.language} label={l.language} count={l.count} max={total}
                                            note={t('ac_rate_percent', { rate: percent(l.ac_count, l.count) })} bar="bg-primary" />
                                    ))}
                                </ul>
                            </div>
                        </div>
                    )}
                </div>
            )}
        </section>
    );
}

function Share({ label, count, max, note, bar }: { label: string; count: number; max: number; note: string; bar: string }) {
    return (
        <li>
            <div className="mb-1 flex items-baseline justify-between gap-3 text-sm">
                <span className="min-w-0 break-words">{label}</span>
                <span className="shrink-0 tabular-nums">
                    <span className="font-semibold">{count.toLocaleString()}</span>
                    <span className="ml-2 text-muted-foreground">{note}</span>
                </span>
            </div>
            <div aria-hidden className="h-1.5 rounded-full bg-muted">
                <div className={cn('h-full rounded-full', bar)} style={{ width: `${count * 100 / max}%` }} />
            </div>
        </li>
    );
}
