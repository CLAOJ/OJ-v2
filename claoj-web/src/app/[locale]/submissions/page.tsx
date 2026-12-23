'use client';

import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useSearchParams } from 'next/navigation';
import api, { apiErrorMessage } from '@/lib/api';
import { APIResponse, Submission, PaginatedList, ContestDetail } from '@/types';
import { Badge } from '@/components/ui/Badge';
import { Skeleton } from '@/components/ui/Skeleton';
import { Link } from '@/navigation';
import { useRef, useState } from 'react';
import { useEventChannel } from '@/contexts/WebSocketContext';
import { useDebounce } from '@/hooks/useDebounce';
import {
    User,
    Hash,
    Building2,
    BrainCircuit,
    RefreshCw,
    RotateCcw,
    Shield,
    SlidersHorizontal,
    ChevronDown,
    X
} from 'lucide-react';
import { cn, getStatusVariant } from '@/lib/utils';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import { buildSubmissionListParams, addFilterValue, removeFilterValue } from '@/lib/submissionFilters';
import { VERDICT_CODES, statusKey } from '@/lib/submissionStatus';
import ResultChart from '@/components/submissions/ResultChart';
import { formatMemoryMb } from '@/lib/submissionDetail';
import { formatAgoShort } from '@/lib/date';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { toast } from 'sonner';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const RESULTS = VERDICT_CODES;

type LanguageOption = { key: string; name: string; short_name?: string };

// v1 row.html:86-97: no usage figures while a submission is queued/grading or
// errored, and TLE's time is meaningless.
const NO_USAGE_STATUSES = ['QU', 'P', 'G', 'CE', 'IE', 'AB'];

function submissionTime(s: Submission): string {
    if (NO_USAGE_STATUSES.includes(s.status) || s.result === 'TLE' || s.time == null) return '-';
    return `${(s.time * 1000).toFixed(0)}ms`;
}

/** Case score as v1 prints it: integers bare, fractions to two places. */
function formatScore(n: number): string {
    return Number.isInteger(n) ? String(n) : n.toFixed(2);
}

function submissionMemory(s: Submission): string {
    return NO_USAGE_STATUSES.includes(s.status) ? '-' : formatMemoryMb(s.memory);
}

export default function SubmissionListPage() {
    const t = useTranslations('Submissions');
    const tCommon = useTranslations('Common');
    const searchParams = useSearchParams();
    const { user } = useAuth();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const isAdmin = !!(user?.is_admin || user?.is_staff);

    // Live list: any judged/queued submission refetches the current page.
    // The API decides visibility (contest admins and participants included),
    // so no client-side filtering can hide rows. At most one refetch a second.
    const refetchTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
    const scheduleRefetch = () => {
        if (refetchTimer.current) return;
        refetchTimer.current = setTimeout(() => {
            refetchTimer.current = null;
            queryClient.invalidateQueries({ queryKey: ['submissions'] });
        }, 1000);
    };
    // The global channel carries only events this account may see (the hub
    // filters per viewer); a contest list also follows its contest channel,
    // which the server only opens to viewers of that contest's scoreboard.
    useEventChannel('submissions', scheduleRefetch);
    useEventChannel(searchParams.get('contest') ? `contest_${searchParams.get('contest')}` : null, scheduleRefetch);
    const [rejudging, setRejudging] = useState<number | null>(null);
    const rejudge = async (id: number) => {
        if (!(await confirm(t('rejudgeConfirm')))) return;
        setRejudging(id);
        try {
            await api.post(`/admin/submission/${id}/rejudge`);
            queryClient.invalidateQueries({ queryKey: ['submissions'] });
        } catch (err) {
            toast.error(apiErrorMessage(err, t('rejudgeError')));
        } finally {
            setRejudging(null);
        }
    };
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(PAGE_SIZE_OPTIONS[2]);
    // The profile's "View submissions" link deep-links into a prefiltered list.
    // Follow the URL when it changes, not only on mount: navigating from
    // another profile while this page is mounted must reseed the filter. The
    // adjustment runs during render (React's documented pattern) so the first
    // query already uses the new value.
    const urlUser = searchParams.get('user');
    const urlBest = searchParams.get('best') === '1';
    const urlBySize = searchParams.get('sort') === 'size';
    const urlContest = searchParams.get('contest') ?? '';
    const urlProblem = searchParams.get('problem') ?? '';
    const [userFilter, setUserFilter] = useState(urlUser ?? '');
    const [problemFilter, setProblemFilter] = useState(urlProblem);
    // Problem stats (best mode) lists accepted solutions by default; the full
    // list is what "All submissions" is for. The visitor can still change it.
    const [resultFilters, setResultFilters] = useState<string[]>(urlBest ? ['AC'] : []);
    const [langFilters, setLangFilters] = useState<string[]>([]);
    const [orgFilter, setOrgFilter] = useState('');
    // `best=1` comes from the problem page's "Best solutions" link; it is a
    // mode, not a filter the visitor edits here. It ranks fastest first.
    const [bestOnly, setBestOnly] = useState(urlBest);
    // In best mode on one problem: rank by shortest source (Kattis-style)
    // instead of score. Across problems sizes don't compare, so the switch
    // only shows with a problem filter, and the backend ignores it without.
    const [bySize, setBySize] = useState(urlBySize);
    const [seenUrlUser, setSeenUrlUser] = useState(urlUser);
    if (urlUser !== seenUrlUser) {
        setSeenUrlUser(urlUser);
        setUserFilter(urlUser ?? '');
        setPage(1);
    }
    const [seenUrlProblem, setSeenUrlProblem] = useState(urlProblem);
    if (urlProblem !== seenUrlProblem) {
        setSeenUrlProblem(urlProblem);
        setProblemFilter(urlProblem);
        setPage(1);
    }
    const [seenUrlBest, setSeenUrlBest] = useState(urlBest);
    if (urlBest !== seenUrlBest) {
        setSeenUrlBest(urlBest);
        setBestOnly(urlBest);
        setResultFilters(urlBest ? ['AC'] : []);
        setPage(1);
    }
    const [seenUrlBySize, setSeenUrlBySize] = useState(urlBySize);
    if (urlBySize !== seenUrlBySize) {
        setSeenUrlBySize(urlBySize);
        setBySize(urlBySize);
        setPage(1);
    }
    // The text boxes update on every keystroke; the list, the chart and the
    // layout wait until typing pauses, so "abc" is one request, not three.
    const userQuery = useDebounce(userFilter, 300);
    const problemQuery = useDebounce(problemFilter, 300);
    const canRankBySize = bestOnly && problemQuery !== '';
    const showSize = canRankBySize && bySize;
    // `?contest=<key>` scopes the list to one contest (v1's contest submission
    // pages). It is a mode like best: the visitor cannot edit it here.
    const contestFilter = urlContest;

    const { data: contest } = useQuery({
        queryKey: ['contest', contestFilter],
        queryFn: async () => {
            const res = await api.get<ContestDetail>(`/contest/${contestFilter}`);
            return res.data;
        },
        enabled: !!contestFilter,
    });

    const { data: languages } = useQuery({
        // Not ['languages']: the problem forms keep the whole response there, this is its list.
        queryKey: ['languages-public'],
        queryFn: async () => {
            const res = await api.get<APIResponse<LanguageOption[]>>('/languages');
            return res.data.data;
        }
    });
    // Friendly names for the language column: v1 prints the short name.
    const languageNames = new Map((languages ?? []).map(l => [l.key, l]));

    const { data: organizations } = useQuery({
        queryKey: ['organizations', 'filter'],
        queryFn: async () => {
            const res = await api.get<PaginatedList<{ id: number; name: string }>>('/organizations', {
                params: { page_size: 100 }
            });
            return res.data.data;
        }
    });

    const { data, isLoading } = useQuery({
        queryKey: ['submissions', page, pageSize, userQuery, problemQuery, resultFilters, langFilters, orgFilter, bestOnly, showSize, contestFilter],
        queryFn: async () => {
            const res = await api.get<PaginatedList<Submission>>('/submissions', {
                params: buildSubmissionListParams({
                    user: userQuery,
                    problem: problemQuery,
                    results: resultFilters,
                    languages: langFilters,
                    organization: orgFilter,
                    contest: contestFilter,
                    best: bestOnly,
                    bySize: showSize,
                    page,
                    pageSize,
                })
            });
            return res.data;
        }
    });

    const submissions = data?.data || [];

    // Phones fold the filter panel; the toggle shows how many are set.
    const [filtersOpen, setFiltersOpen] = useState(false);
    const activeFilters = (userFilter ? 1 : 0) + (problemFilter ? 1 : 0) + (orgFilter ? 1 : 0)
        + resultFilters.length + langFilters.length;
    const mine = !!user && userFilter === user.username;

    const resetFilters = () => {
        setUserFilter('');
        setProblemFilter('');
        setResultFilters(bestOnly ? ['AC'] : []);
        setLangFilters([]);
        setOrgFilter('');
        setPage(1);
    };

    const filterSelectClass = 'w-full h-10 lg:h-12 bg-muted/30 border border-transparent rounded-md px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none cursor-pointer';

    return (
        <div className="max-w-7xl mx-auto space-y-3 lg:space-y-4 lg:mt-4 pb-20">
            <div className="flex flex-col md:flex-row justify-between md:items-end gap-3 md:gap-6">
                <header className="space-y-2 min-w-0">
                    <div className="flex items-center justify-between gap-3">
                        <h1 className="text-2xl md:text-5xl font-semibold tracking-tight md:tracking-tighter flex items-center gap-2.5 md:gap-4">
                            <BrainCircuit className="text-muted-foreground size-7 md:size-12" />
                            {t('title')}
                        </h1>
                        {/* Phones: the two things people do here most, one tap each. */}
                        <div className="flex shrink-0 items-center gap-2 lg:hidden">
                            {user && (
                                <button
                                    type="button"
                                    aria-pressed={mine}
                                    onClick={() => { setUserFilter(mine ? '' : user.username); setPage(1); }}
                                    className={cn(
                                        'h-11 sm:h-9 inline-flex items-center gap-1.5 rounded-md border px-3 text-sm font-medium transition-colors',
                                        mine ? 'border-primary bg-primary text-primary-foreground' : 'bg-card'
                                    )}
                                >
                                    <User size={15} />{t('mine')}
                                </button>
                            )}
                            <button
                                type="button"
                                onClick={() => setFiltersOpen(o => !o)}
                                aria-expanded={filtersOpen}
                                aria-controls="submission-filters"
                                // Solid only while open; the count says filters are set
                                // without making a closed panel look open.
                                className={cn(
                                    'h-11 sm:h-9 inline-flex items-center gap-1.5 rounded-md border px-3 text-sm font-medium transition-colors',
                                    filtersOpen ? 'border-primary bg-primary text-primary-foreground' : 'bg-card'
                                )}
                            >
                                <SlidersHorizontal size={16} />
                                {tCommon('filters')}
                                {activeFilters > 0 && (
                                    <span className={cn('grid min-w-5 h-5 place-items-center rounded-full px-1 text-[11px] font-semibold', filtersOpen ? 'bg-primary-foreground text-primary' : 'bg-primary text-primary-foreground')}>{activeFilters}</span>
                                )}
                                <ChevronDown size={14} className={cn('transition-transform', filtersOpen && 'rotate-180')} />
                            </button>
                        </div>
                    </div>
                    {bestOnly && (
                        <div className="flex flex-wrap items-center gap-2">
                            <Badge variant="warning" title={showSize ? t('sizeHint') : t('bestModeHint')} className="h-7">
                                {t('bestModeBadge')}
                            </Badge>
                            {canRankBySize && (
                                <div role="group" aria-label={t('rankBy')} className="inline-flex h-7 rounded-md border bg-card p-0.5 text-xs font-medium">
                                    {([false, true] as const).map(size => (
                                        <button
                                            key={String(size)}
                                            type="button"
                                            aria-pressed={bySize === size}
                                            onClick={() => { setBySize(size); setPage(1); }}
                                            title={size ? t('sizeHint') : t('bestModeHint')}
                                            className={cn(
                                                'inline-flex items-center rounded px-2.5 transition-colors',
                                                bySize === size ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground',
                                            )}
                                        >
                                            {size ? t('rankShortest') : t('rankFastest')}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                    )}
                    {contestFilter && (
                        <div className="flex flex-wrap items-center gap-2">
                            <Badge variant="outline" title={t('contestModeHint')}>
                                {t('contestModeBadge')}
                            </Badge>
                            <Link
                                href={`/contest/${contestFilter}`}
                                className="text-sm font-medium text-primary hover:underline"
                            >
                                {contest?.name ?? contestFilter}
                            </Link>
                        </div>
                    )}
                </header>
            </div>

            {/* Filters, with the problem's overall verdict chart beside them.
                The folded-panel class sits on the panel, not on this wrapper:
                a phone that filtered by problem must still see the chart with
                the filters closed. */}
            <div className={cn(problemQuery && 'grid gap-4 lg:grid-cols-[minmax(0,1fr)_14rem]')}>
            <div id="submission-filters" className={cn('grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 lg:gap-4 p-4 lg:p-6 rounded-md bg-card border shadow-sm', !filtersOpen && 'max-lg:hidden')}>
                <div className="col-span-full flex items-center justify-between gap-3">
                    <div className="flex items-center gap-3">
                        <SlidersHorizontal size={20} className="text-muted-foreground" />
                        <h2 className="text-xs font-semibold text-primary">{tCommon('filters')}</h2>
                    </div>
                    <div className="flex items-center gap-2">
                        <button
                            type="button"
                            onClick={resetFilters}
                            className="h-8 px-3 lg:px-4 rounded-md bg-muted/30 border hover:bg-muted font-medium text-xs flex items-center gap-2 transition-colors"
                        >
                            <RotateCcw size={14} /> {tCommon('reset')}
                        </button>
                        {/* Phones: close from here too, without scrolling back to the toggle. */}
                        <button
                            type="button"
                            onClick={() => setFiltersOpen(false)}
                            aria-controls="submission-filters"
                            className="lg:hidden h-8 px-3 rounded-md border bg-muted/30 hover:bg-muted font-medium text-xs flex items-center gap-1.5 transition-colors"
                        >
                            <X size={14} /> {tCommon('close')}
                        </button>
                    </div>
                </div>
                <div className="space-y-2">
                    <label htmlFor="submissions-user" className="text-xs font-medium text-muted-foreground ml-1">{t('usernameLabel')}</label>
                    <div className="relative">
                        <User className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/40" size={16} />
                        <input
                            id="submissions-user"
                            type="text"
                            placeholder={t('searchUserPlaceholder')}
                            className="w-full h-10 lg:h-12 bg-muted/30 border border-transparent rounded-md pl-11 lg:pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none"
                            value={userFilter}
                            onChange={(e) => { setUserFilter(e.target.value); setPage(1); }}
                        />
                    </div>
                </div>

                <div className="space-y-2">
                    <label htmlFor="submissions-problem" className="text-xs font-medium text-muted-foreground ml-1">{t('problemCodeLabel')}</label>
                    <div className="relative">
                        <Hash className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/40" size={16} />
                        <input
                            id="submissions-problem"
                            type="text"
                            placeholder={t('problemCodePlaceholder')}
                            className="w-full h-10 lg:h-12 bg-muted/30 border border-transparent rounded-md pl-11 lg:pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none"
                            value={problemFilter}
                            onChange={(e) => { setProblemFilter(e.target.value); setPage(1); }}
                        />
                    </div>
                </div>

                <div className="space-y-2">
                    <label htmlFor="submissions-organization" className="text-xs font-medium text-muted-foreground ml-1">{t('organizationLabel')}</label>
                    <div className="relative">
                        <Building2 className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/40" size={16} />
                        <select
                            id="submissions-organization"
                            className="w-full h-10 lg:h-12 bg-muted/30 border border-transparent rounded-md pl-11 lg:pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none cursor-pointer"
                            value={orgFilter}
                            onChange={(e) => { setOrgFilter(e.target.value); setPage(1); }}
                        >
                            <option value="">{t('allOrganizationsOption')}</option>
                            {organizations?.map(o => <option key={o.id} value={o.id}>{o.name}</option>)}
                        </select>
                    </div>
                </div>

                {/* v1's multi-select shape: one closed "add" select with the chosen
                    values as removable tags, instead of a chip cloud. The tags go
                    below it so the selects stay level across the row. */}
                <div className="space-y-2 sm:col-span-2 lg:col-span-1">
                    <label htmlFor="verdict-filter" className="text-xs font-medium text-muted-foreground ml-1">{t('verdictLabel')}</label>
                    <select
                        id="verdict-filter"
                        value=""
                        className={filterSelectClass}
                        onChange={(e) => {
                            if (!e.target.value) return;
                            setResultFilters(addFilterValue(resultFilters, e.target.value));
                            setPage(1);
                        }}
                    >
                        <option value="">{t('addVerdictPlaceholder')}</option>
                        {RESULTS.filter(r => !resultFilters.includes(r)).map(r => (
                            <option key={r} value={r}>{r}</option>
                        ))}
                    </select>
                    {resultFilters.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                            {resultFilters.map(r => (
                                <span key={r} className="inline-flex items-center gap-1 pl-2.5 pr-1 h-7 rounded-md bg-primary/15 text-primary text-xs font-medium">
                                    {r}
                                    <button
                                        type="button"
                                        aria-label={t('removeFilter', { name: r })}
                                        onClick={() => { setResultFilters(removeFilterValue(resultFilters, r)); setPage(1); }}
                                        className="p-0.5 rounded hover:bg-primary/20 transition-colors"
                                    >
                                        <X size={12} />
                                    </button>
                                </span>
                            ))}
                        </div>
                    )}
                </div>

                <div className="space-y-2 sm:col-span-2">
                    <label htmlFor="language-filter" className="text-xs font-medium text-muted-foreground ml-1">{t('language')}</label>
                    <select
                        id="language-filter"
                        value=""
                        className={filterSelectClass}
                        onChange={(e) => {
                            if (!e.target.value) return;
                            setLangFilters(addFilterValue(langFilters, e.target.value));
                            setPage(1);
                        }}
                    >
                        <option value="">{t('addLanguagePlaceholder')}</option>
                        {(languages ?? []).filter(l => !langFilters.includes(l.key)).map(l => (
                            <option key={l.key} value={l.key}>{l.short_name || l.key}</option>
                        ))}
                    </select>
                    {langFilters.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                            {langFilters.map(key => {
                                const lang = (languages ?? []).find(l => l.key === key);
                                const label = lang?.short_name || key;
                                return (
                                    <span key={key} title={lang?.name} className="inline-flex items-center gap-1 pl-2.5 pr-1 h-7 rounded-md bg-primary/15 text-primary text-xs font-medium">
                                        {label}
                                        <button
                                            type="button"
                                            aria-label={t('removeFilter', { name: label })}
                                            onClick={() => { setLangFilters(removeFilterValue(langFilters, key)); setPage(1); }}
                                            className="p-0.5 rounded hover:bg-primary/20 transition-colors"
                                        >
                                            <X size={12} />
                                        </button>
                                    </span>
                                );
                            })}
                        </div>
                    )}
                </div>
            </div>
            {problemQuery && (
                // The problem as a whole: the user, verdict and language filters
                // don't change it. A contest scope still applies (v1 hides other
                // submissions during a contest).
                <ResultChart filters={{ problem: problemQuery, contest: contestFilter }} />
            )}
            </div>

            <div className="bg-card border rounded-md overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="w-full text-left border-collapse text-sm tabular-nums">
                        <thead>
                            <tr className="bg-muted/30 border-b text-xs font-medium text-muted-foreground">
                                {/* Phones: the verdict badges speak for themselves, and the
                                    label ("Trạng thái") would widen the column on every row. */}
                                <th className="pl-3 pr-1 sm:px-3 py-2 whitespace-nowrap"><span className="max-sm:sr-only">{tCommon('status')}</span></th>
                                <th className="pl-2 pr-3 sm:px-3 py-2">{t('problem')}</th>
                                <th className="hidden sm:table-cell px-3 py-2">{t('user')}</th>
                                <th className="hidden sm:table-cell px-3 py-2 text-right">{t('time')}</th>
                                <th className="hidden md:table-cell px-3 py-2 text-right">{t('memory')}</th>
                                {showSize && <th className="px-3 py-2 text-right" title={t('sizeHint')}>{t('size')}</th>}
                                <th className="hidden sm:table-cell px-3 py-2 text-right">{t('date')}</th>
                                {isAdmin && <th className="hidden sm:table-cell px-3 py-2 text-right"><span className="sr-only">{t('adminActions')}</span></th>}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-border">
                            {isLoading ? (
                                Array.from({ length: 15 }).map((_, i) => (
                                    <tr key={i}>
                                        <td colSpan={6 + (isAdmin ? 1 : 0) + (showSize ? 1 : 0)} className="px-3 py-2"><Skeleton className="h-5 w-full rounded" /></td>
                                    </tr>
                                ))
                            ) : (
                                submissions.map((s) => {
                                    const verdict = s.result || s.status;
                                    const lang = languageNames.get(s.language);
                                    return (
                                        <tr key={s.id} className="h-10 hover:bg-muted/40 transition-colors">
                                            {/* v1 row: verdict, case score and language read as one unit. */}
                                            <td className="pl-3 pr-1 sm:px-3 whitespace-nowrap">
                                                <Link href={`/submission/${s.id}`} className="inline-flex items-center gap-2 hover:underline underline-offset-4">
                                                    <Badge variant={getStatusVariant(verdict)} title={t(`status.${statusKey(verdict)}`)} className="min-w-10 justify-center px-1.5 py-0.5 rounded text-xs font-semibold">
                                                        {verdict}
                                                    </Badge>
                                                    <span className="hidden sm:inline text-xs text-muted-foreground">
                                                        {s.case_total ? `${formatScore(s.case_points)}/${formatScore(s.case_total)} · ` : ''}
                                                        <span title={lang?.name}>{lang?.short_name || s.language}</span>
                                                    </span>
                                                </Link>
                                            </td>
                                            <td className="max-lg:relative pl-2 pr-3 sm:px-3 max-sm:py-2 sm:min-w-40 max-w-0 w-full">
                                                {/* Phones drop the user, score, language, time and date
                                                    columns and show them in two lines laid out like an
                                                    inbox: the date pinned right of the problem, so it is
                                                    never the part cut off, then the user on the left and
                                                    the numbers in fixed columns under the date. The
                                                    numbers open the submission, a bigger target than
                                                    the badge. */}
                                                <div className="flex items-baseline gap-2">
                                                    <Link href={`/problem/${s.problem}`} className="max-lg:relative max-lg:z-10 block min-w-0 flex-1 truncate font-medium hover:text-primary hover:underline underline-offset-4" title={s.problem}>
                                                        {s.problem_name || s.problem}
                                                    </Link>
                                                    <time
                                                        dateTime={s.date}
                                                        title={dayjs(s.date).format('L HH:mm:ss')}
                                                        className="sm:hidden shrink-0 text-xs text-muted-foreground whitespace-nowrap"
                                                    >
                                                        {formatAgoShort(s.date)}
                                                    </time>
                                                </div>
                                                <div className="sm:hidden mt-0.5 flex items-center gap-2 whitespace-nowrap text-xs text-muted-foreground">
                                                    <Link href={`/user/${s.user}`} className="max-lg:relative max-lg:z-10 min-w-0 flex-1 truncate font-semibold">{s.user}</Link>
                                                    {/* Phones: this link carries the whole row, so it
                                                        opens the submission wherever the row is tapped.
                                                        The problem and user links sit above it (z-10). */}
                                                    <Link href={`/submission/${s.id}`} className="max-lg:after:absolute max-lg:after:inset-0 max-lg:after:content-[''] flex shrink-0 items-center gap-1.5 text-right tabular-nums">
                                                        <span className="min-w-8">{s.case_total ? `${formatScore(s.case_points)}/${formatScore(s.case_total)}` : ''}</span>
                                                        <span className="min-w-9" title={lang?.name}>{lang?.short_name || s.language}</span>
                                                        <span className="min-w-11">{submissionTime(s)}</span>
                                                    </Link>
                                                </div>
                                            </td>
                                            <td className="hidden sm:table-cell px-3 whitespace-nowrap">
                                                <Link href={`/user/${s.user}`} title={s.user} className="block max-w-36 lg:max-w-none truncate font-medium hover:text-primary hover:underline underline-offset-4">{s.user}</Link>
                                            </td>
                                            <td className="hidden sm:table-cell px-3 text-right text-xs text-muted-foreground whitespace-nowrap">{submissionTime(s)}</td>
                                            <td className="hidden md:table-cell px-3 text-right text-xs text-muted-foreground whitespace-nowrap">{submissionMemory(s)}</td>
                                            {showSize && (
                                                <td className="px-3 text-right text-xs font-semibold whitespace-nowrap">
                                                    {s.source_size != null ? `${s.source_size.toLocaleString()} B` : ''}
                                                </td>
                                            )}
                                            <td className="hidden sm:table-cell px-3 text-right text-xs text-muted-foreground whitespace-nowrap" title={dayjs(s.date).format('L HH:mm:ss')}>
                                                {dayjs(s.date).fromNow()}
                                            </td>
                                            {isAdmin && (
                                                <td className="hidden sm:table-cell px-3 text-right whitespace-nowrap">
                                                    <span className="inline-flex items-center gap-1">
                                                        <button
                                                            type="button"
                                                            onClick={() => rejudge(s.id)}
                                                            disabled={rejudging === s.id}
                                                            aria-label={`${t('rejudge')} #${s.id}`}
                                                            title={t('rejudge')}
                                                            className="p-1.5 rounded text-muted-foreground hover:text-foreground hover:bg-muted disabled:opacity-50"
                                                        >
                                                            <RefreshCw size={14} className={cn(rejudging === s.id && 'animate-spin')} />
                                                        </button>
                                                        <Link
                                                            href={`/admin/submissions/${s.id}`}
                                                            aria-label={`${t('adminActions')} #${s.id}`}
                                                            title={t('adminActions')}
                                                            className="p-1.5 rounded text-muted-foreground hover:text-foreground hover:bg-muted"
                                                        >
                                                            <Shield size={14} />
                                                        </Link>
                                                    </span>
                                                </td>
                                            )}
                                        </tr>
                                    );
                                })
                            )}
                        </tbody>
                    </table>
                </div>
            </div>

            <PaginationBar
                page={page}
                onPageChange={setPage}
                total={data?.total}
                hasMore={data?.has_more}
                pageSize={pageSize}
                onPageSizeChange={size => { setPageSize(size); setPage(1); }}
            />
        </div>
    );
}