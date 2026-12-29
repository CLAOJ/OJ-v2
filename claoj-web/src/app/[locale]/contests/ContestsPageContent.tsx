'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useJoinContest } from '@/hooks/useJoinContest';
import { AccessIcons } from '@/components/contests/AccessIcons';
import { useStoredFlag } from '@/hooks/useStoredFlag';
import { ModeBadges } from '@/components/contests/ModeBadges';
import { RegisterButton } from '@/components/contests/RegisterButton';
import api from '@/lib/api';
import { Contest } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Badge } from '@/components/ui/Badge';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import { useDebounce } from '@/hooks/useDebounce';
import { clockOffset, formatCountdown, contestTagPath } from '@/lib/contestView';
import { Link } from '@/navigation';
import { useSearchParams } from 'next/navigation';
import { useState, useEffect } from 'react';
import {
    Trophy,
    Clock,
    Calendar,
    Users,
    ChevronRight,
    Search,
    Play,
    Timer,
    History
} from 'lucide-react';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import duration from 'dayjs/plugin/duration';
import { contestFormatLabel } from '@/lib/utils';
import { formatDuration as formatSpan } from '@/lib/date';
import type { LucideIcon } from 'lucide-react';

dayjs.extend(relativeTime);
dayjs.extend(duration);

export default function ContestsPageContent({ initialTag = '' }: { initialTag?: string } = {}) {
    const t = useTranslations('Contest');
    const { join, isJoining, dialog } = useJoinContest();
    const searchParams = useSearchParams();
    const [search, setSearch] = useState('');
    // One request per pause in typing instead of one per keystroke.
    const debouncedSearch = useDebounce(search, 300);
    // The tag filter follows the URL: ?tag=<name> (v1 /contests/tag/<name>).
    // Kept in sync so navigating between tag links reseeds it.
    const urlTag = initialTag || searchParams.get('tag') || '';
    const [tag, setTag] = useState(urlTag);
    const [seenTag, setSeenTag] = useState(urlTag);
    const [page, setPage] = useState(1);
    const [showRestricted, setShowRestricted] = useStoredFlag('claoj:contests-restricted', true);
    const [pageSize, setPageSize] = useState<number>(PAGE_SIZE_OPTIONS[1]);
    const [deviceNow, setNow] = useState(() => Date.now());

    if (urlTag !== seenTag) {
        setSeenTag(urlTag);
        setTag(urlTag);
        setPage(1);
    }

    useEffect(() => {
        const timer = setInterval(() => setNow(Date.now()), 1000);
        return () => clearInterval(timer);
    }, []);

    // The API caps page_size at 100 and now reports the filtered total, so the
    // list pages instead of requesting everything in one call and silently
    // dropping every contest past the cap.
    const { data: contestsData, isLoading } = useQuery({
        queryKey: ['contests', debouncedSearch, tag, showRestricted, page, pageSize],
        queryFn: async () => {
            const res = await api.get<{ results: Contest[]; total: number; now?: string }>('/contests', {
                params: {
                    search: debouncedSearch,
                    page,
                    page_size: pageSize,
                    ...(tag ? { tag } : {}),
                    ...(showRestricted ? {} : { restricted: 0 })
                }
            });
            return { ...res.data, clock: clockOffset(res.data.now) };
        }
    });

    const allContests = contestsData?.results || [];
    const now = dayjs(deviceNow + (contestsData?.clock ?? 0));
    // Nothing left for them to do in it while it runs.
    const done = (c: Contest) => !!(c.left || c.time_up);

    const active = allContests.filter(c => c.is_joined && !done(c) && now.isBefore(dayjs(c.end_time)));
    const ongoing = allContests.filter(c => (!c.is_joined || done(c)) && now.isAfter(dayjs(c.start_time)) && now.isBefore(dayjs(c.end_time)));
    const upcoming = allContests.filter(c => now.isBefore(dayjs(c.start_time)));
    const past = allContests.filter(c => now.isAfter(dayjs(c.end_time)));

    const formatDuration = (start: string, end: string) => formatSpan(dayjs(end).diff(dayjs(start)));

    const renderContestTable = ({ contests, title, icon: Icon, emptyMsg }: { contests: Contest[], title: string, icon: LucideIcon, emptyMsg: string }) => (
        <div className="space-y-4">
            <div className="flex items-center gap-2 border-b pb-2">
                <Icon size={20} className="text-primary" />
                <h2 className="text-lg md:text-xl font-semibold tracking-tight">{title}</h2>
                <span className="ml-auto text-xs font-medium px-2 py-0.5 bg-muted rounded">
                    {contests.length}
                </span>
            </div>

            {contests.length === 0 ? (
                <p className="text-sm text-muted-foreground italic py-4 px-6 bg-muted/20 rounded-xl border border-dashed text-center">
                    {emptyMsg}
                </p>
            ) : (
                <div className="border rounded-xl bg-card overflow-hidden shadow-sm">
                    <div className="overflow-x-auto">
                        {/* Phones: each row becomes a card (name, then time and
                            players, then the actions) instead of a table four
                            columns wide that scrolls sideways. */}
                        <table className="block md:table w-full text-left border-collapse text-sm">
                            <thead className="hidden md:table-header-group bg-muted/50 border-b text-xs font-medium text-muted-foreground">
                                <tr>
                                    <th className="px-3 xl:px-6 py-3">{t('title')}</th>
                                    <th className="px-3 xl:px-6 py-3">{t('duration')}</th>
                                    <th className="px-3 xl:px-6 py-3 text-center">{t('users')}</th>
                                    <th className="px-3 xl:px-6 py-3 text-right"></th>
                                </tr>
                            </thead>
                            <tbody className="block md:table-row-group divide-y">
                                {contests.map((c) => {
                                    const isRunning = now.isAfter(dayjs(c.start_time)) && now.isBefore(dayjs(c.end_time));
                                    const startsAt = dayjs(c.start_time);
                                    const endsAt = dayjs(c.end_time);
                                    // Live countdown mirrors the contest page: time to
                                    // the start while upcoming, time to the end while
                                    // running, nothing once it has ended.
                                    const countdown = now.isBefore(startsAt)
                                        ? { label: t('startIn'), ms: startsAt.diff(now) }
                                        : now.isBefore(endsAt)
                                            ? { label: t('endsIn'), ms: endsAt.diff(now) }
                                            : null;

                                    return (
                                        <tr key={c.key} className="grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 gap-y-2 px-4 py-3 md:table-row md:p-0 hover:bg-muted/30 transition-colors group">
                                            <td className="col-span-2 block md:table-cell md:px-3 md:py-2.5 xl:px-6 xl:py-4">
                                                <div className="flex flex-col gap-1">
                                                    <div className="flex items-center gap-1.5">
                                                        <Link href={`/contest/${c.key}`} className="min-w-0 font-medium text-[15px] md:text-base hover:text-primary transition-colors">
                                                            {c.name}
                                                        </Link>
                                                        <AccessIcons contest={c} />
                                                    </div>
                                                    <div className="flex items-center gap-2 flex-wrap">
                                                        <span className="text-xs text-muted-foreground font-mono">{c.key}</span>
                                                        {c.is_rated && <Badge variant="warning" className="text-xs h-4 ">{t('rated')}</Badge>}
                                                        <ModeBadges contest={c} className="h-4" />
                                                        {c.format && c.format !== 'default' && <Badge variant="outline" className="text-xs h-4 ">{contestFormatLabel(c.format, c.format)}</Badge>}
                                                        {c.tags && c.tags.map(tag => (
                                                            <Link key={tag.id} href={contestTagPath(tag.name)}>
                                                                <Badge
                                                                    variant="secondary"
                                                                    className="text-xs h-4 hover:opacity-80 transition-opacity"
                                                                    style={{ backgroundColor: tag.color + '20', color: tag.color, border: `1px solid ${tag.color}40` }}
                                                                >
                                                                    #{tag.name}
                                                                </Badge>
                                                            </Link>
                                                        ))}
                                                    </div>
                                                </div>
                                            </td>
                                            <td className="block md:table-cell md:px-3 md:py-2.5 xl:px-6 xl:py-4">
                                                <div className="flex flex-wrap items-baseline gap-x-2 md:flex-col md:items-start">
                                                    <span className="font-medium whitespace-nowrap">
                                                        {formatDuration(c.start_time, c.end_time)}
                                                    </span>
                                                    <span className="text-xs text-muted-foreground whitespace-nowrap">
                                                        {dayjs(c.start_time).format('D MMM, HH:mm')}
                                                    </span>
                                                    {countdown && (
                                                        <span className="md:mt-1 flex items-center gap-1 text-xs font-medium text-primary max-md:basis-full md:whitespace-nowrap">
                                                            <Clock size={12} className="shrink-0" />
                                                            {countdown.label} {formatCountdown(countdown.ms)}
                                                        </span>
                                                    )}
                                                </div>
                                            </td>
                                            <td className="block md:table-cell md:px-3 md:py-2.5 xl:px-6 xl:py-4 text-right md:text-center text-muted-foreground font-medium">
                                                <div className="flex items-center justify-end md:justify-center gap-1">
                                                    <Users size={14} /> {c.user_count}
                                                </div>
                                                {now.isBefore(dayjs(c.start_time)) && !!c.registered_count && (
                                                    <div className="text-xs mt-0.5">{t('registeredCount', { count: c.registered_count })}</div>
                                                )}
                                            </td>
                                            <td className="col-span-2 block md:table-cell md:px-3 md:py-2.5 xl:px-6 xl:py-4 md:text-right max-md:has-[>div:empty]:hidden">
                                                <div className="flex flex-wrap md:flex-nowrap md:justify-end gap-2">
                                                    {!c.is_joined && isRunning && (
                                                        <button
                                                            onClick={() => join(c)}
                                                            disabled={isJoining}
                                                            className="disabled:opacity-50 bg-success hover:bg-success/90 text-success-foreground whitespace-nowrap px-4 py-1.5 min-h-10 sm:min-h-0 rounded-lg text-xs font-medium transition-all flex items-center gap-1 shadow-sm"
                                                        >
                                                            <Play size={14} fill="currentColor" /> {t('join')}
                                                        </button>
                                                    )}
                                                    {c.left && isRunning && <span className="text-xs text-muted-foreground md:max-w-48">{t('leftNote')}</span>}
                                                    {c.time_up && !c.left && isRunning && <span className="text-xs text-muted-foreground md:max-w-48">{t('timeUpNote')}</span>}
                                                    {c.is_joined && !done(c) && isRunning && (
                                                        <Link
                                                            href={`/contest/${c.key}`}
                                                            className="bg-primary hover:bg-primary/90 text-primary-foreground whitespace-nowrap px-4 py-1.5 min-h-10 sm:min-h-0 rounded-lg text-xs font-medium transition-all flex items-center gap-1 shadow-sm "
                                                        >
                                                            <Trophy size={14} /> {t('enter')}
                                                        </Link>
                                                    )}
                                                    {now.isBefore(dayjs(c.start_time)) && (
                                                        <RegisterButton contest={c} registered={!!c.is_registered} size="sm" />
                                                    )}
                                                    {!isRunning && !now.isAfter(dayjs(c.end_time)) && (
                                                        <Link
                                                            href={`/contest/${c.key}`}
                                                            className="border border-muted-foreground/20 hover:bg-muted px-4 py-1.5 min-h-10 sm:min-h-0 max-sm:flex max-sm:items-center max-sm:justify-center rounded-lg text-xs font-medium transition-all"
                                                        >
                                                            {t('details')}
                                                        </Link>
                                                    )}
                                                    {now.isAfter(dayjs(c.end_time)) && (
                                                        <>
                                                            <button
                                                                onClick={() => join(c)}
                                                                disabled={isJoining}
                                                                className="text-primary hover:text-primary/80 whitespace-nowrap px-2 py-1 min-h-10 sm:min-h-0 max-sm:flex max-sm:items-center max-sm:justify-center text-xs font-medium transition-colors border rounded-md disabled:opacity-50"
                                                            >
                                                                {t('virtualJoin')}
                                                            </button>
                                                            <Link href={`/contest/${c.key}`} className="p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:grid max-sm:place-items-center hover:bg-muted rounded-md transition-colors">
                                                                <ChevronRight size={18} />
                                                            </Link>
                                                        </>
                                                    )}
                                                </div>
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                </div>
            )}
        </div>
    );

    return (
        <div className="max-w-6xl mx-auto space-y-6 md:space-y-12 pb-20">
            {dialog}
            <header className="space-y-4">
                <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl md:text-4xl font-semibold tracking-tight flex items-center gap-2.5 md:gap-3">
                            <Trophy className="text-primary size-7 md:size-9" />
                            {t('title')}
                        </h1>
                        <p className="text-sm md:text-base text-muted-foreground mt-1">{t('pageSubtitle')}</p>
                    </div>

                    <div className="flex items-center gap-3">
                        <Link
                            href="/contests/calendar"
                            className="flex max-md:shrink-0 items-center gap-2 h-10 px-3 max-md:whitespace-nowrap md:h-auto md:px-4 md:py-2.5 bg-primary/10 text-primary hover:bg-primary/20 rounded-xl text-sm font-medium transition-all border border-primary/20"
                        >
                            <Calendar size={18} />
                            <span>{t('viewCalendar')}</span>
                        </Link>
                        <div className="relative w-full md:w-64">
                            <Search className="absolute left-3 md:left-4 top-1/2 -translate-y-1/2 text-muted-foreground/50" size={18} />
                            <input
                                type="text"
                                placeholder={t('searchPlaceholder')}
                                className="w-full h-10 md:h-12 bg-card border rounded-md pl-10 md:pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 transition-all outline-none"
                                value={search}
                                onChange={(e) => { setSearch(e.target.value); setPage(1); }}
                            />
                        </div>
                    </div>
                </div>
                <label className="flex min-h-10 w-fit cursor-pointer items-center gap-2 text-sm sm:min-h-8">
                    <input
                        type="checkbox"
                        className="size-5 rounded accent-primary sm:size-4"
                        checked={showRestricted}
                        onChange={e => { setShowRestricted(e.target.checked); setPage(1); }}
                    />
                    {t('showRestricted')}
                </label>
            </header>

            {tag && (
                <div className="flex flex-wrap items-center gap-3 -mt-6">
                    <Badge variant="secondary" className="text-sm px-3 py-1">{t('tagFilter', { tag })}</Badge>
                    <Link
                        href="/contests"
                        className="text-xs font-medium text-muted-foreground hover:text-primary transition-colors"
                    >
                        {t('clearTagFilter')}
                    </Link>
                </div>
            )}

            {isLoading ? (
                <div className="space-y-12">
                    {[1, 2, 3].map(i => (
                        <div key={i} className="space-y-4">
                            <Skeleton className="h-8 w-48" />
                            <Skeleton className="h-48 w-full rounded-md" />
                        </div>
                    ))}
                </div>
            ) : (
                <div className="space-y-8 md:space-y-12">
                    {active.length > 0 && renderContestTable({ contests: active, title: t('active'), icon: Timer, emptyMsg: "" })}

                    {renderContestTable({ contests: ongoing, title: t('ongoing'), icon: Play, emptyMsg: t('noScheduled') })}

                    {renderContestTable({ contests: upcoming, title: t('upcoming'), icon: Calendar, emptyMsg: t('noScheduled') })}

                    {renderContestTable({ contests: past, title: t('pastContests'), icon: History, emptyMsg: t('noPast') })}

                    <PaginationBar
                        page={page}
                        onPageChange={setPage}
                        total={contestsData?.total}
                        pageSize={pageSize}
                        onPageSizeChange={(size) => { setPageSize(size); setPage(1); }}
                    />
                </div>
            )}
        </div>
    );
}
