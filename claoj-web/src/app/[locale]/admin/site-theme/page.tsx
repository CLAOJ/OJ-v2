'use client';

import { useState } from 'react';
import { flushSync } from 'react-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { ArrowDown, ArrowUp, Plus, Save, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { adminSiteThemeApi, type SiteThemeConfig, type SiteThemeInput, type ThemeSchedule } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { formatShortDate } from '@/lib/date';
import { SEASONS, type Season } from '@/lib/season';
import { useDebounce } from '@/hooks/useDebounce';
import { Alert } from '@/components/ui/Alert';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { DayMonthField } from './DayMonthField';
import { GreetingFields } from './GreetingFields';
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

/** `id` follows a row when it moves. `fresh` is a row that was never
 * saved, and `touched` one whose days were set by hand. */
type Row = SiteThemeConfig['schedule'][number] & { id: number; dirty: boolean; fresh: boolean; touched: boolean };

let lastId = 0;
const toRow = (s: SiteThemeConfig['schedule'][number]): Row => ({ ...s, id: ++lastId, dirty: false, fresh: false, touched: false });

const newRow = (s: ThemeSchedule): Row => ({ ...s, from: '', until: '', id: ++lastId, dirty: true, fresh: true, touched: false });

/** What the API takes for a row. */
const toSchedule = ({ theme, start, end, yearly, lunar }: Row): ThemeSchedule => ({ theme, start, end, yearly, lunar });

const dayMonth = (day: string) => `${day.slice(-2)}/${day.slice(-5, -3)}`;
/** A yearly row shows no year. */
const showDay = (day: string, yearly: boolean) => (yearly ? dayMonth(day) : formatShortDate(day));

/**
 * `past` when the API left no run for the row, `running` when the run holding
 * today starts on it or before, `upcoming` otherwise. An edited row has lost its
 * run, so `dirty` is what still tells it apart from a row that is over. A row that
 * would be running is `skipped` when the saved mode is a look picked by hand, or
 * when a row above it shows instead.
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
    const [greetings, setGreetings] = useState(config.greetings);

    const themeName = (name: SiteThemeInput['theme']) => t(`names.${name}`);

    const save = useMutation({
        mutationFn: () =>
            adminSiteThemeApi.save({
                mode,
                theme,
                schedule: rows.map(toSchedule),
                english,
                greetings,
            }),
        onSuccess: ({ data: saved }) => {
            queryClient.setQueryData<SiteThemeConfig>(queryKey, saved);
            setRows(saved.schedule.map(toRow));
            setMode(saved.mode);
            setTheme(saved.theme);
            setEnglish(saved.english);
            setGreetings(saved.greetings);
            toast.success(t('saved'));
        },
        onError: (err) => {
            // A 400 names the problem with a `code` and the 1-based rows behind it.
            const refused = (err as { response?: { data?: { code?: string; rows?: number[]; theme?: Season; language?: 'vi' | 'en' } } })?.response?.data;
            if (refused?.code === 'greeting' && refused.theme) {
                toast.error(t('error_greeting', { field: t(`greeting_${refused.language ?? 'vi'}`), theme: themeName(refused.theme), max: config.greeting_max }));
            } else if (refused?.code) {
                const [row = 0] = refused.rows ?? [];
                toast.error(t(`error_${refused.code}`, { row }));
            } else {
                toast.error(apiErrorMessage(err, t('saveFailed')));
            }
        },
    });

    const change = (id: number, patch: Partial<Row>) =>
        setRows(rs => rs.map(r => (r.id === id ? { ...r, ...patch, from: '', until: '', dirty: true } : r)));

    // Changed days of a yearly row lose the year of its first run: it is then on every year.
    const setDays = (r: Row, days: { start?: string; end?: string }) => {
        const { start, end } = { ...r, ...days };
        change(r.id, { touched: true, ...(r.yearly ? { start: start.slice(-5), end: end.slice(-5) } : { start, end }) });
    };

    // A new row goes over to the calendar of its theme: with the usual days, or with the
    // ones typed in.
    const setRowTheme = (r: Row, name: Season) => {
        const usual = config.suggested.find(u => u.theme === name);
        const other = r.fresh && usual !== undefined && usual.lunar !== r.lunar;
        const named: Row = { ...r, theme: name, ...(other && !r.touched ? { ...usual, yearly: true } : {}), from: '', until: '', dirty: true };
        setRows(rs => rs.map(x => (x.id === r.id ? named : x)));
        if (other && r.touched) void convert(named, 'lunar');
    };

    // The API turns the days of a row over. A row that was edited meanwhile is left alone.
    const convert = async (r: Row, to: 'lunar' | 'dated') => {
        let row;
        try {
            row = (await adminSiteThemeApi.preview([toSchedule(r)])).data.rows[0];
        } catch (err) {
            toast.error(apiErrorMessage(err, t('previewFailed')));
            return;
        }
        const days = to === 'lunar' ? row.switched : row.dated;
        if (row.code || !days.start) {
            toast.error(t(`error_${row.code || 'date'}`, { row: rows.findIndex(x => x.id === r.id) + 1 }));
            return;
        }
        const patch = to === 'lunar' ? { lunar: !r.lunar } : { yearly: false };
        setRows(rs => rs.map(x => (x === r ? { ...r, ...patch, ...days, from: '', until: '', dirty: true, touched: true } : x)));
    };

    const move = (i: number, by: 1 | -1, button: HTMLButtonElement) => {
        flushSync(() => setRows(rs => {
            const next = [...rs];
            [next[i], next[i + by]] = [{ ...rs[i + by], dirty: true }, { ...rs[i], dirty: true }];
            return next;
        }));
        button.focus(); // the row takes its button along, which can drop the focus
    };

    // What the unsaved rows come to, a moment after the last change. While the answer is
    // for other rows than the ones on the page, there is none.
    const wanted = JSON.stringify(rows.map(toSchedule));
    const asked = useDebounce(wanted, 300);
    const preview = useQuery({
        queryKey: ['admin-site-theme-preview', asked],
        queryFn: async () => (await adminSiteThemeApi.preview(JSON.parse(asked))).data,
        enabled: asked !== '[]',
    });
    const answer = wanted === asked ? preview.data : undefined;

    /** The solar day under a day of a lunar row, or why there is none. */
    const solarDay = (r: Row, i: number, side: 'from' | 'until') => {
        const row = answer?.rows[i];
        if (!r.lunar) return null;
        if (wanted === asked && preview.isError) return side === 'from' ? t('previewFailed') : null;
        if (row?.code) return side === 'from' ? t(`error_${row.code}`, { row: i + 1 }) : null;
        return row?.[side] ? t('solarDay', { day: showDay(row[side], r.yearly) }) : null;
    };

    const dayCell = (r: Row, i: number, side: 'start' | 'end') => {
        const label = `${t(side)} ${i + 1}`;
        return (
            <TableCell className="align-top">
                {r.lunar || r.yearly ? (
                    <DayMonthField value={r[side]} label={label} lunar={r.lunar} withYear={!r.yearly} onChange={day => setDays(r, { [side]: day })} />
                ) : (
                    <Input
                        type="date"
                        value={r[side]}
                        aria-label={label}
                        onChange={e => setDays(r, { [side]: e.target.value })}
                        className="sm:h-9 w-44 sm:w-36 sm:px-2"
                    />
                )}
                {r.lunar && <p className="mt-1 min-h-4 max-w-56 text-xs text-muted-foreground">{solarDay(r, i, side === 'start' ? 'from' : 'until')}</p>}
            </TableCell>
        );
    };

    /** Yearly rows of a lunar festival that go by the solar calendar. */
    const solarFestivals = rows.filter(r => r.yearly && !r.lunar && config.suggested.some(u => u.theme === r.theme && u.lunar));

    // The nearest schedule the manual look steps over, by the run that starts first.
    const skipped = rows.filter(r => r.from !== '').reduce<Row | null>((best, r) => (!best || r.from < best.from ? r : best), null);
    // The run that holds today, so the "now showing" line can say until when.
    const running = config.schedule.find(r => r.theme === config.active && r.from !== '' && r.from <= config.today);
    // It ends early when a row above it starts before its last day.
    const runningUntil = running && config.schedule.slice(0, config.schedule.indexOf(running))
        .filter(r => r.from > config.today && r.from <= running.until)
        .map(r => new Date(Date.parse(r.from) - 86_400_000).toISOString().slice(0, 10))
        .reduce((first, day) => (day < first ? day : first), running.until);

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
                        : t('activeSchedule', { theme: themeName(config.active), until: running && runningUntil ? showDay(runningUntil, running.yearly) : '' })}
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
                                    from: showDay(skipped.from, skipped.yearly),
                                    until: showDay(skipped.until, skipped.yearly),
                                })}
                            </p>
                        )}
                    </Alert>
                )}
            </fieldset>

            <div className="overflow-x-auto rounded-lg border">
                <Table className="sm:[&_td]:px-2 sm:[&_th]:px-2">
                    <TableHeader>
                        <TableRow>
                            <TableHead>#</TableHead>
                            <TableHead>{t('theme')}</TableHead>
                            <TableHead>{t('start')}</TableHead>
                            <TableHead>{t('end')}</TableHead>
                            <TableHead>{t('yearly')}</TableHead>
                            <TableHead>{t('lunar')}</TableHead>
                            <TableHead>{t('status')}</TableHead>
                            <TableHead />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {rows.length === 0 && (
                            <TableRow>
                                <TableCell colSpan={8} className="py-8 text-center text-muted-foreground">{t('empty')}</TableCell>
                            </TableRow>
                        )}
                        {rows.map((r, i) => (
                            <TableRow key={r.id}>
                                <TableCell className="align-top">
                                    <div className="flex min-h-10 items-center gap-1 sm:min-h-9">
                                        <span className="w-5 font-mono text-sm">{i + 1}</span>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            className="sm:px-1.5"
                                            aria-label={`${t('moveUp')} ${i + 1}`}
                                            disabled={i === 0}
                                            onClick={e => move(i, -1, e.currentTarget)}
                                        >
                                            <ArrowUp className="h-4 w-4" />
                                        </Button>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            className="sm:px-1.5"
                                            aria-label={`${t('moveDown')} ${i + 1}`}
                                            disabled={i === rows.length - 1}
                                            onClick={e => move(i, 1, e.currentTarget)}
                                        >
                                            <ArrowDown className="h-4 w-4" />
                                        </Button>
                                    </div>
                                </TableCell>
                                <TableCell className="align-top">
                                    <div className="w-56">
                                        <Select
                                            value={r.theme}
                                            aria-label={`${t('theme')} ${i + 1}`}
                                            onChange={e => setRowTheme(r, e.target.value as Season)}
                                            className="sm:h-9"
                                        >
                                            {THEMES.map(s => <option key={s} value={s}>{themeName(s)}</option>)}
                                        </Select>
                                    </div>
                                </TableCell>
                                {dayCell(r, i, 'start')}
                                {dayCell(r, i, 'end')}
                                <TableCell className="align-top">
                                    <label className="flex min-h-10 min-w-10 items-center sm:min-h-9">
                                        <input
                                            type="checkbox"
                                            checked={r.yearly}
                                            aria-label={`${t('yearly')} ${i + 1}`}
                                            onChange={e => (e.target.checked
                                                ? change(r.id, { touched: true, yearly: true, start: r.start.slice(-5), end: r.end.slice(-5) })
                                                : convert(r, 'dated'))}
                                            className="h-4 w-4"
                                        />
                                    </label>
                                </TableCell>
                                <TableCell className="align-top">
                                    <label className="flex min-h-10 min-w-10 items-center sm:min-h-9">
                                        <input
                                            type="checkbox"
                                            role="switch"
                                            checked={r.lunar}
                                            aria-label={`${t('lunar')} ${i + 1}`}
                                            onChange={() => convert(r, 'lunar')}
                                            className="h-4 w-4"
                                        />
                                    </label>
                                </TableCell>
                                <TableCell className="whitespace-nowrap align-top text-sm"><span className="flex min-h-10 items-center sm:min-h-9">{t(statusOf(r, config))}</span></TableCell>
                                <TableCell>
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        aria-label={`${t('remove')} ${i + 1}`}
                                        onClick={() => setRows(rs => rs.filter(x => x.id !== r.id))}
                                    >
                                        <Trash2 className="h-4 w-4" />
                                    </Button>
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </div>

            {wanted === asked && preview.isError && <p className="text-sm text-destructive">{t('clashFailed')}</p>}
            {answer && answer.clashes.length > 0 && (
                <Alert variant="warning">
                    <p className="text-sm font-medium">{t('clashTitle')}</p>
                    <ul className="list-disc pl-5 text-sm">
                        {answer.clashes.map(({ rows: [a, b], from, until }) => (
                            <li key={`${a}-${b}-${from}`}>
                                {t('clash', {
                                    row: a,
                                    theme: themeName(rows[a - 1].theme),
                                    other: b,
                                    otherTheme: themeName(rows[b - 1].theme),
                                    days: from === until ? dayMonth(from) : `${dayMonth(from)} – ${dayMonth(until)}`,
                                })}
                            </li>
                        ))}
                    </ul>
                </Alert>
            )}
            {solarFestivals.length > 0 && (
                <Alert variant="warning">
                    <p className="text-sm">{t('solarFestival', { rows: solarFestivals.map(r => rows.indexOf(r) + 1).join(', ') })}</p>
                </Alert>
            )}
            <div className="space-y-1 text-xs text-muted-foreground">
                <p>{t('orderHint')}</p>
                <p>{t('lunarHint', { year: String(config.lunar_last_year) })}</p>
            </div>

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
                    <Button variant="outline" onClick={() => setRows(rs => [...rs, newRow({ theme: 'noel', start: config.today, end: config.today, yearly: false, lunar: false })])}>
                        <Plus className="mr-2 h-4 w-4" />
                        {t('add')}
                    </Button>
                </div>
            )}

            <section className="space-y-3">
                <div>
                    <h2 className="text-sm font-semibold">{t('previewTitle')}</h2>
                    <p className="text-sm text-muted-foreground">{t('greetingHint')}</p>
                </div>
                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {THEMES.map(s => {
                        const usual = config.suggested.find(u => u.theme === s);
                        return (
                            <div key={s} role="group" aria-label={themeName(s)} className="space-y-2 rounded-lg border p-3">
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
                                                setRows(rs => [...rs, newRow({ ...usual, yearly: true })]);
                                                toast.info(t('scheduled', { theme: themeName(s) }));
                                            }}
                                        >
                                            {t('schedule')}
                                        </Button>
                                    )}
                                </div>
                                <ThemePreview season={s} greeting={greetings[s]} />
                                <GreetingFields
                                    value={greetings[s]}
                                    usual={config.default_greetings[s]}
                                    max={config.greeting_max}
                                    readOnly={!canEdit}
                                    onChange={greeting => setGreetings(all => ({ ...all, [s]: greeting }))}
                                />
                            </div>
                        );
                    })}
                </div>
            </section>

            {canEdit && (
                <div className="sticky bottom-0 z-10 flex border-t bg-background py-3">
                    <Button onClick={() => save.mutate()} loading={save.isPending} disabled={save.isPending}>
                        {!save.isPending && <Save className="mr-2 h-4 w-4" />}
                        {t('save')}
                    </Button>
                </div>
            )}
        </div>
    );
}
