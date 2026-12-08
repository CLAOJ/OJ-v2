'use client';

import { useEffect, useMemo, useState } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { CalendarDays, ChevronLeft, ChevronRight } from 'lucide-react';
import api from '@/lib/api';
import { cn } from '@/lib/utils';
import type { UserStreak } from '@/types';

/** Monday-first weeks of a month (month is 0-based); null pads both ends. */
export function monthGrid(year: number, month: number): (number | null)[][] {
    const first = (new Date(Date.UTC(year, month, 1)).getUTCDay() + 6) % 7; // Monday = 0
    const days = new Date(Date.UTC(year, month + 1, 0)).getUTCDate();
    const cells: (number | null)[] = [...Array(first).fill(null)];
    for (let d = 1; d <= days; d++) cells.push(d);
    while (cells.length % 7 !== 0) cells.push(null);
    const rows: (number | null)[][] = [];
    for (let i = 0; i < cells.length; i += 7) rows.push(cells.slice(i, i + 7));
    return rows;
}

/** The profile activity heatmap's 5 levels: 0 for none, else ceil(count / max * 4). */
export function levelOf(count: number, max: number): number {
    return count === 0 ? 0 : Math.max(1, Math.ceil((count / Math.max(1, max)) * 4));
}

const LEVEL_CLASS = ['bg-muted', 'bg-primary/20', 'bg-primary/40', 'bg-primary/60', 'bg-primary'];

const pad = (n: number) => String(n).padStart(2, '0');
const key = (y: number, m: number, d: number) => `${y}-${pad(m + 1)}-${pad(d)}`;
/** Months since year 0, so months compare and step as integers. */
const monthIndex = (date: string) => Number(date.slice(0, 4)) * 12 + Number(date.slice(5, 7)) - 1;

function formatLeft(ms: number): string {
    const s = Math.max(0, Math.floor(ms / 1000));
    return `${pad(Math.floor(s / 3600))}:${pad(Math.floor(s / 60) % 60)}:${pad(s % 60)}`;
}

export function StreakCalendarView({ streak, onDayEnd }: { streak: UserStreak; onDayEnd: () => void }) {
    const t = useTranslations('StreakCalendar');
    const locale = useLocale();
    const todayMonth = monthIndex(streak.today);
    const solvedDays = Object.keys(streak.solved_counts);
    const firstMonth = solvedDays.length ? Math.min(todayMonth, ...solvedDays.map(monthIndex)) : todayMonth;
    const [shown, setShown] = useState(todayMonth);
    const year = Math.floor(shown / 12);
    const month = shown % 12;

    const endsAt = Date.parse(streak.day_ends_at);
    const [left, setLeft] = useState(() => endsAt - Date.now());
    useEffect(() => {
        const tick = () => setLeft(endsAt - Date.now());
        tick();
        const id = setInterval(tick, 1000);
        return () => clearInterval(id);
    }, [endsAt]);
    // Ask for the new day at 0, then every 5 s until it arrives: the browser
    // clock can run ahead of the server's, which then still sends today.
    const overdueStep = left <= 0 ? Math.floor(-left / 5000) : -1;
    useEffect(() => {
        if (overdueStep >= 0) onDayEnd();
    }, [overdueStep]); // eslint-disable-line react-hooks/exhaustive-deps

    const frozen = useMemo(() => new Set(streak.frozen_days), [streak.frozen_days]);
    const max = useMemo(() => {
        let m = 0;
        for (let d = 1; d <= 31; d++) m = Math.max(m, streak.solved_counts[key(year, month, d)] ?? 0);
        return m;
    }, [streak.solved_counts, year, month]);

    const heading = new Intl.DateTimeFormat(locale === 'vi' ? 'vi-VN' : 'en-US', {
        month: 'long', year: 'numeric', timeZone: 'UTC',
    }).format(new Date(Date.UTC(year, month, 1)));
    const weekdays = t('weekdays').split(',');

    return (
        <div className="p-4 rounded-md bg-card border shadow-sm space-y-3">
            <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2 min-w-0">
                    <CalendarDays size={18} className="text-muted-foreground shrink-0" />
                    <h3 className="text-xs font-semibold text-primary capitalize truncate">{heading}</h3>
                </div>
                <div className="flex items-center gap-1">
                    <button type="button" aria-label={t('prevMonth')} disabled={shown <= firstMonth}
                        onClick={() => setShown(shown - 1)}
                        className="p-1 rounded hover:bg-muted disabled:opacity-30 disabled:pointer-events-none">
                        <ChevronLeft size={16} />
                    </button>
                    <button type="button" aria-label={t('nextMonth')} disabled={shown >= todayMonth}
                        onClick={() => setShown(shown + 1)}
                        className="p-1 rounded hover:bg-muted disabled:opacity-30 disabled:pointer-events-none">
                        <ChevronRight size={16} />
                    </button>
                </div>
            </div>
            <p className="text-xs text-muted-foreground tabular-nums">
                {t('dayLeft', { day: Number(streak.today.slice(8, 10)), time: formatLeft(left) })}
            </p>
            <div className="grid grid-cols-7 gap-1 text-center">
                {weekdays.map(w => (
                    <span key={w} className="text-[10px] font-medium text-muted-foreground">{w}</span>
                ))}
                {monthGrid(year, month).flat().map((d, i) => {
                    if (d === null) return <span key={`pad-${i}`} />;
                    const k = key(year, month, d);
                    const count = streak.solved_counts[k] ?? 0;
                    const level = levelOf(count, max);
                    const isFrozen = count === 0 && frozen.has(k);
                    const isToday = k === streak.today;
                    return (
                        <span
                            key={k}
                            data-testid={`day-${d}`}
                            data-level={level}
                            data-frozen={isFrozen ? 'true' : undefined}
                            data-today={isToday ? 'true' : undefined}
                            title={isFrozen ? t('frozen') : t('newProblems', { n: count })}
                            className={cn(
                                'aspect-square rounded-sm flex items-center justify-center text-[10px] tabular-nums',
                                isFrozen ? 'bg-sky-300 dark:bg-sky-700' : LEVEL_CLASS[level],
                                level >= 3 && 'text-primary-foreground',
                                isToday && 'ring-2 ring-primary ring-offset-1 ring-offset-card',
                            )}
                        >
                            {isFrozen ? '❄' : d}
                        </span>
                    );
                })}
            </div>
            <div className="grid grid-cols-2 gap-2 text-center">
                <div className="rounded-md bg-muted/40 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-muted-foreground">{t('current')}</p>
                    <p className="text-sm font-bold">🔥 {t('days', { n: streak.current })}</p>
                </div>
                <div className="rounded-md bg-muted/40 py-2">
                    <p className="text-[10px] uppercase tracking-wide text-muted-foreground">{t('best')}</p>
                    <p className="text-sm font-bold">{t('days', { n: streak.longest })}</p>
                </div>
            </div>
            <p className="text-xs text-muted-foreground text-center">{t('rule')}</p>
        </div>
    );
}

/** The signed-in user's streak calendar; shares the profile's streak cache. */
export function StreakCalendar({ username }: { username: string }) {
    const queryClient = useQueryClient();
    const queryKey = ['user', username, 'streak'];
    const { data } = useQuery({
        queryKey,
        queryFn: async () => (await api.get<UserStreak>(`/user/${username}/streak`)).data,
        // Fresh on every visit: people come back here right after an AC.
        staleTime: 0,
    });
    if (!data?.solved_counts) return null;
    return <StreakCalendarView streak={data} onDayEnd={() => queryClient.invalidateQueries({ queryKey })} />;
}
