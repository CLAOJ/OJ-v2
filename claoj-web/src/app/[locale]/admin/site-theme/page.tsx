'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { Plus, Save, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { adminSiteThemeApi, type SiteThemeConfig, type SiteThemeInput } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { formatShortDate } from '@/lib/date';
import { SEASONS, type Season } from '@/lib/season';
import { Alert } from '@/components/ui/Alert';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { ThemePreview } from './ThemePreview';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from '@/components/ui/Table';

const THEMES = Object.keys(SEASONS) as Season[];
/** Their yearly days follow the lunar calendar (lunarDays in the API). */
const LUNAR: Season[] = ['tet', 'hung-kings', 'mid-autumn'];

type Row = SiteThemeConfig['schedule'][number] & { dirty: boolean };

const toRow = (s: SiteThemeConfig['schedule'][number]): Row =>
    ({ theme: s.theme, start: s.start, end: s.end, yearly: s.yearly, from: s.from, until: s.until, dirty: false });

/** A new row starts today, today, not yearly -- and is unsaved by definition. */
const blankRow = (today: string): Row =>
    ({ theme: 'noel', start: today, end: today, yearly: false, from: '', until: '', dirty: true });

/**
 * `past` when the API left no run for the row, `running` when the run holding
 * today starts on it or before, `upcoming` otherwise. An edited row has lost its
 * run, so `dirty` is what still tells it apart from a row that is over. A row that
 * would be running is `skipped` when the saved mode is a look picked by hand, or
 * when Tet shows instead of it.
 */
const statusOf = (row: Row, { today, mode, active }: SiteThemeConfig) =>
    row.dirty ? 'unsaved'
        : row.from === '' ? 'past'
            : row.from > today ? 'upcoming'
                : mode === 'schedule' && row.theme === active ? 'running' : 'skipped';

// Admin editor for the holiday themes: which days each one is on. Days are
// Vietnam dates, the same ones the API works out `today` and `active` from.
export default function SiteThemeAdminPage() {
    const t = useTranslations('Admin.siteTheme');
    const queryKey = ['admin-site-theme'];
    const { data, error, refetch } = useQuery({
        queryKey,
        queryFn: async () => (await adminSiteThemeApi.get()).data,
        gcTime: 0, // never open the page on a stale copy
    });

    if (!data) {
        return error
            ? <ErrorState message={apiErrorMessage(error, t('loadFailed'))} onRetry={() => refetch()} />
            : <p className="text-sm text-muted-foreground">{t('loading')}</p>;
    }
    return <SiteThemeEditor config={data} />;
}

function SiteThemeEditor({ config }: { config: SiteThemeConfig }) {
    const t = useTranslations('Admin.siteTheme');
    const canEdit = hasPerm(useAuth().user, 'judge.change_miscconfig');
    const queryClient = useQueryClient();
    const queryKey = ['admin-site-theme'];
    // The editor owns the unsaved rows, so a failed background refetch keeps them.
    const [rows, setRows] = useState<Row[]>(() => config.schedule.map(toRow));
    const [mode, setMode] = useState<SiteThemeInput['mode']>(config.mode);
    const [theme, setTheme] = useState<SiteThemeInput['theme']>(config.theme);
    const [english, setEnglish] = useState<Season[]>(config.english);

    const themeName = (name: SiteThemeInput['theme']) => t(`names.${name}`);

    const save = useMutation({
        mutationFn: () =>
            adminSiteThemeApi.save({
                mode,
                theme,
                schedule: rows.map((r) => ({ theme: r.theme, start: r.start, end: r.end, yearly: r.yearly })),
                english,
            }),
        onSuccess: ({ data: saved }) => {
            queryClient.setQueryData<SiteThemeConfig>(queryKey, saved);
            setRows(saved.schedule.map(toRow));
            setMode(saved.mode);
            setTheme(saved.theme);
            setEnglish(saved.english);
            toast.success(t('saved'));
        },
        onError: (err) => {
            // A 400 names the problem with a `code` and the 1-based rows behind it.
            const refused = (err as { response?: { data?: { code?: string; rows?: number[] } } })?.response?.data;
            if (refused?.code) {
                // The row codes always name a row, and overlap names two more.
                const [row = 0, other = 0] = refused.rows ?? [];
                toast.error(t(`error_${refused.code}`, { row, other, theme: rows[row - 1] ? themeName(rows[row - 1].theme) : '' }));
            } else {
                toast.error(apiErrorMessage(err, t('saveFailed')));
            }
        },
    });

    const update = (i: number, patch: Partial<Row>) =>
        setRows(rs => rs.map((r, j) => (j === i ? { ...r, ...patch, from: '', until: '', dirty: true } : r)));

    // The nearest schedule the manual look steps over, by the run that starts first.
    const skipped = rows.filter(r => r.from !== '').reduce<Row | null>((best, r) => (!best || r.from < best.from ? r : best), null);
    // The run that holds today, so the "now showing" line can say until when.
    const running = config.schedule.find(r => r.theme === config.active && r.from !== '' && r.from <= config.today);

    return (
        <div className="space-y-6">
            <div>
                <h1 className="text-2xl font-bold">{t('title')}</h1>
                <p className="text-sm text-muted-foreground">{t('description')}</p>
            </div>

            <p className="text-sm">
                {config.active === 'default'
                    ? t('activeDefault')
                    : config.mode === 'manual'
                        ? t('activeManual', { theme: themeName(config.active) })
                        : t('activeSchedule', { theme: themeName(config.active), until: running ? formatShortDate(running.until) : '' })}
            </p>

            <fieldset disabled={!canEdit} className="min-w-0 space-y-6">
            <fieldset className="rounded-lg border p-4">
                <legend className="px-1 text-sm font-semibold">{t('modeLabel')}</legend>
                <div className="flex flex-wrap items-center gap-x-6 gap-y-2">
                    <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                        <input
                            type="radio"
                            name="site-theme-mode"
                            className="h-4 w-4 border-input accent-primary"
                            checked={mode === 'schedule'}
                            onChange={() => setMode('schedule')}
                        />
                        <span>{t('modeSchedule')}</span>
                    </label>
                    <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                        <input
                            type="radio"
                            name="site-theme-mode"
                            className="h-4 w-4 border-input accent-primary"
                            checked={mode === 'manual'}
                            onChange={() => setMode('manual')}
                        />
                        <span>{t('modeManual')}</span>
                    </label>
                    <div className="w-56">
                        <Select
                            value={theme}
                            aria-label={t('theme')}
                            disabled={mode !== 'manual'}
                            onChange={e => setTheme(e.target.value as SiteThemeInput['theme'])}
                            className="sm:h-9"
                        >
                            <option value="default">{themeName('default')}</option>
                            {THEMES.map(s => <option key={s} value={s}>{themeName(s)}</option>)}
                        </Select>
                    </div>
                </div>
                {mode === 'manual' && theme !== 'default' && !english.includes(theme) && (
                    <p className="mt-2 text-sm text-muted-foreground">{t('manualNotEnglish', { theme: themeName(theme) })}</p>
                )}
                {mode === 'manual' && (
                    <Alert variant="warning" className="mt-3">
                        <p className="text-sm">{t('manualWarning')}</p>
                        {skipped && (
                            <p className="text-sm">
                                {t('manualSkips', {
                                    theme: themeName(skipped.theme),
                                    from: formatShortDate(skipped.from),
                                    until: formatShortDate(skipped.until),
                                })}
                            </p>
                        )}
                    </Alert>
                )}
            </fieldset>

            <div className="overflow-x-auto rounded-lg border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>#</TableHead>
                            <TableHead>{t('theme')}</TableHead>
                            <TableHead>{t('start')}</TableHead>
                            <TableHead>{t('end')}</TableHead>
                            <TableHead>{t('yearly')}</TableHead>
                            <TableHead>{t('status')}</TableHead>
                            <TableHead />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={7} className="py-8 text-center text-muted-foreground">{t('empty')}</TableCell>
                            </TableRow>
                        )}
                        {rows.map((r, i) => (
                            <TableRow key={i}>
                                <TableCell className="font-mono text-sm">{i + 1}</TableCell>
                                <TableCell>
                                    <div className="w-56">
                                        <Select
                                            value={r.theme}
                                            aria-label={`${t('theme')} ${i + 1}`}
                                            onChange={e => update(i, { theme: e.target.value as Row['theme'] })}
                                            className="sm:h-9"
                                        >
                                            {THEMES.map(s => <option key={s} value={s}>{themeName(s)}</option>)}
                                        </Select>
                                    </div>
                                </TableCell>
                                <TableCell>
                                    <Input
                                        type="date"
                                        value={r.start}
                                        aria-label={`${t('start')} ${i + 1}`}
                                        onChange={e => update(i, { start: e.target.value })}
                                        className="sm:h-9 w-44"
                                    />
                                </TableCell>
                                <TableCell>
                                    <Input
                                        type="date"
                                        value={r.end}
                                        aria-label={`${t('end')} ${i + 1}`}
                                        onChange={e => update(i, { end: e.target.value })}
                                        className="sm:h-9 w-44"
                                    />
                                </TableCell>
                                <TableCell>
                                    <label className="flex min-h-10 items-center sm:min-h-0">
                                        <input
                                            type="checkbox"
                                            checked={r.yearly}
                                            aria-label={`${t('yearly')} ${i + 1}`}
                                            onChange={e => update(i, { yearly: e.target.checked })}
                                            className="h-4 w-4"
                                        />
                                    </label>
                                </TableCell>
                                <TableCell className="whitespace-nowrap text-sm">{t(statusOf(r, config))}</TableCell>
                                <TableCell>
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        aria-label={`${t('remove')} ${i + 1}`}
                                        onClick={() => setRows(rs => rs.filter((_, j) => j !== i))}
                                    >
                                        <Trash2 className="h-4 w-4" />
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </div>

            {rows.some(r => LUNAR.includes(r.theme) && r.yearly) && (
                <p className="text-xs text-muted-foreground">{t('lunarYearlyHint')}</p>
            )}
            {rows.some(r => r.theme === 'valentine') && (
                <p className="text-xs text-muted-foreground">{t('valentineHint')}</p>
            )}
            {rows.some(r => r.theme === 'hung-kings') && rows.some(r => r.theme === 'reunification') && (
                <p className="text-xs text-muted-foreground">{t('hungKingsHint')}</p>
            )}

            <fieldset className="rounded-lg border p-4">
                <legend className="px-1 text-sm font-semibold">{t('englishTitle')}</legend>
                <p className="text-sm text-muted-foreground">{t('englishHint')}</p>
                <div className="mt-2 grid gap-x-6 gap-y-1 sm:grid-cols-2 xl:grid-cols-3">
                    {THEMES.map(s => (
                        <label key={s} className="flex min-h-10 items-center gap-2 text-sm sm:min-h-8">
                            <input
                                type="checkbox"
                                className="h-4 w-4 shrink-0 accent-primary"
                                checked={english.includes(s)}
                                onChange={e => setEnglish(on => (e.target.checked ? [...on, s] : on.filter(x => x !== s)))}
                            />
                            <span>{themeName(s)}</span>
                        </label>
                    ))}
                </div>
            </fieldset>
            </fieldset>

            {canEdit && (
                <div className="flex flex-wrap gap-2">
                    <Button variant="outline" onClick={() => setRows(rs => [...rs, blankRow(config.today)])}>
                        <Plus className="mr-2 h-4 w-4" />
                        {t('add')}
                    </Button>
                    <Button onClick={() => save.mutate()} loading={save.isPending} disabled={save.isPending}>
                        {!save.isPending && <Save className="mr-2 h-4 w-4" />}
                        {t('save')}
                    </Button>
                </div>
            )}

            <section className="space-y-3">
                <h2 className="text-sm font-semibold">{t('previewTitle')}</h2>
                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {THEMES.map(s => {
                        const usual = config.suggested.find(u => u.theme === s);
                        return (
                            <div key={s} className="space-y-2 rounded-lg border p-3">
                                <div className="flex min-h-9 items-center gap-2">
                                    <span className="text-sm font-medium">{themeName(s)}</span>
                                    {config.active === s && <Badge className="shrink-0">{t('showing')}</Badge>}
                                    {usual && canEdit && (
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            className="ml-auto shrink-0"
                                            aria-label={`${t('schedule')}: ${themeName(s)}`}
                                            onClick={() => {
                                                setRows(rs => [...rs, { ...usual, yearly: true, from: '', until: '', dirty: true }]);
                                                toast.info(t('scheduled', { theme: themeName(s) }));
                                            }}
                                        >
                                            {t('schedule')}
                                        </Button>
                                    )}
                                </div>
                                <ThemePreview season={s} />
                            </div>
                        );
                    })}
                </div>
            </section>
        </div>
    );
}
