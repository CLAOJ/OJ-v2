'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useTheme } from 'next-themes';
import { toast } from 'sonner';
import Logo from '@/components/navbar/Logo';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Switch } from '@/components/ui/Switch';
import { adminSiteThemeApi, type SiteThemeDays, type SiteThemeSettings } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { SEASONS, seasonImage, toSeason, type Season } from '@/lib/season';
import { cn } from '@/lib/utils';

const MAX_TET_OFFSET = 30;
const range = (n: number) => Array.from({ length: n }, (_, i) => i + 1);
// 2000 is a leap year, so 29 February can be picked.
const daysIn = (month: number) => new Date(2000, month, 0).getDate();
const pad = (n: number) => String(n).padStart(2, '0');

/** A day of Tet's range as DD/MM/YYYY. */
function tetDay(nextTet: string, offset: number) {
    const [y, m, d] = nextTet.split('-').map(Number);
    const day = new Date(y, m - 1, d + offset);
    return `${pad(day.getDate())}/${pad(day.getMonth() + 1)}/${day.getFullYear()}`;
}

/** A piece of the site in the theme's own colours, whatever the site shows now. */
function Preview({ season }: { season: Season }) {
    const t = useTranslations('Admin.siteThemes');
    const { resolvedTheme } = useTheme();
    return (
        <div data-season={season} className={cn(resolvedTheme, 'overflow-hidden rounded-md border bg-background text-foreground')} aria-hidden="true">
            <div className="site-nav relative flex h-14 items-center border-b bg-card px-5">
                <Logo season={season} />
            </div>
            <div className="flex items-center gap-3 p-3 text-sm">
                <span className="rounded bg-primary px-2 py-1 font-medium text-primary-foreground">{t('previewButton')}</span>
                <span className="font-medium text-accent">{t('previewLink')}</span>
                <span className="ml-auto flex gap-1.5">
                    {SEASONS[season].falling.map((image) => <img key={image} src={seasonImage(image)} alt="" className="size-5" />)}
                </span>
            </div>
        </div>
    );
}

function DayPicker({ id, label, value, onChange }: { id: string; label: string; value: number; onChange: (value: number) => void }) {
    const t = useTranslations('Admin.siteThemes');
    const month = Math.floor(value / 100);
    const day = value % 100;
    return (
        <fieldset className="min-w-0 space-y-1.5">
            <legend className="text-sm font-medium">{label}</legend>
            <div className="grid grid-cols-2 gap-2">
                <Select id={`${id}-day`} aria-label={`${label}: ${t('day')}`} value={day} onChange={(e) => onChange(month * 100 + Number(e.target.value))}>
                    {range(daysIn(month)).map((d) => <option key={d} value={d}>{pad(d)}</option>)}
                </Select>
                <Select
                    id={`${id}-month`}
                    aria-label={`${label}: ${t('month')}`}
                    value={month}
                    onChange={(e) => {
                        const next = Number(e.target.value);
                        onChange(next * 100 + Math.min(day, daysIn(next)));
                    }}
                >
                    {range(12).map((m) => <option key={m} value={m}>{t('monthOption', { month: m })}</option>)}
                </Select>
            </div>
        </fieldset>
    );
}

interface ThemeCardProps {
    season: Season;
    settings: SiteThemeSettings;
    busy: boolean;
    onManual: (on: boolean) => void;
    onDays: (days: SiteThemeDays) => Promise<unknown>;
}

function ThemeCard({ season, settings, busy, onManual, onDays }: ThemeCardProps) {
    const t = useTranslations('Admin.siteThemes');
    const saved = settings.themes[season];
    // Days picked but not saved yet.
    const [picked, setPicked] = useState<{ from: number; to: number } | null>(null);
    const { from, to } = picked ?? saved;
    const changed = from !== saved.from || to !== saved.to;
    const tetValid = [-from, to].every((n) => Number.isInteger(n) && n >= 0 && n <= MAX_TET_OFFSET);
    const valid = season !== 'tet' || tetValid;
    // A failed save keeps what was picked.
    const saveDays = (auto: boolean) => onDays({ auto, from, to }).then(() => setPicked(null), () => undefined);
    const name = t(`names.${season}`);

    return (
        <section className={cn('space-y-4 rounded-lg border p-4', settings.showing === season && 'border-primary')} aria-labelledby={`${season}-name`}>
            <div className="flex min-h-6 items-center justify-between gap-2">
                <h2 id={`${season}-name`} className="font-semibold">{name}</h2>
                {settings.showing === season && <Badge>{t('showingBadge')}</Badge>}
            </div>
            <Preview season={season} />
            <div className="flex items-center justify-between gap-3">
                <Label htmlFor={`${season}-manual`}>{t('showNow')}</Label>
                <Switch id={`${season}-manual`} checked={settings.manual === season} disabled={busy} onCheckedChange={onManual} />
            </div>
            <div className="flex items-center justify-between gap-3">
                <Label htmlFor={`${season}-auto`}>{t('showByDate')}</Label>
                <Switch id={`${season}-auto`} checked={saved.auto} disabled={busy || !valid} onCheckedChange={saveDays} />
            </div>
            {season === 'tet' ? (
                <div className="space-y-1.5">
                    <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1.5">
                            <Label htmlFor="tet-before">{t('daysBefore')}</Label>
                            <Input
                                id="tet-before" type="number" inputMode="numeric" min={0} max={MAX_TET_OFFSET}
                                value={Number.isNaN(from) ? '' : -from || 0} aria-invalid={!valid} aria-describedby="tet-hint"
                                onChange={(e) => setPicked({ from: -e.target.valueAsNumber, to })}
                            />
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="tet-after">{t('daysAfter')}</Label>
                            <Input
                                id="tet-after" type="number" inputMode="numeric" min={0} max={MAX_TET_OFFSET}
                                value={Number.isNaN(to) ? '' : to} aria-invalid={!valid} aria-describedby="tet-hint"
                                onChange={(e) => setPicked({ from, to: e.target.valueAsNumber })}
                            />
                        </div>
                    </div>
                    <p id="tet-hint" className={cn('text-xs', valid ? 'text-muted-foreground' : 'text-destructive')}>
                        {!valid
                            ? t('tetInvalid', { max: MAX_TET_OFFSET })
                            : settings.next_tet
                                ? t('tetHint', { tet: tetDay(settings.next_tet, 0), from: tetDay(settings.next_tet, from), to: tetDay(settings.next_tet, to) })
                                : t('tetUnknown')}
                    </p>
                </div>
            ) : (
                <div className="grid gap-3 sm:grid-cols-2">
                    <DayPicker id={`${season}-from`} label={t('from')} value={from} onChange={(v) => setPicked({ from: v, to })} />
                    <DayPicker id={`${season}-to`} label={t('to')} value={to} onChange={(v) => setPicked({ from, to: v })} />
                </div>
            )}
            {season === 'valentine' && <p className="text-xs text-muted-foreground">{t('valentineHint')}</p>}
            {changed && (
                <div className="flex gap-2">
                    <Button size="sm" disabled={busy || !valid} onClick={() => saveDays(saved.auto)}>{t('saveDays')}</Button>
                    <Button size="sm" variant="outline" disabled={busy} onClick={() => setPicked(null)}>{t('cancel')}</Button>
                </div>
            )}
        </section>
    );
}

export default function SiteThemesPage() {
    const t = useTranslations('Admin.siteThemes');
    const queryClient = useQueryClient();
    const queryKey = ['admin-site-themes'];
    const { data, error, refetch } = useQuery({
        queryKey,
        queryFn: async () => (await adminSiteThemeApi.get()).data,
    });

    const nameOf = (key: string) => (toSeason(key) ? t(`names.${key}`) : key);
    const save = useMutation({
        mutationFn: (settings: Pick<SiteThemeSettings, 'manual' | 'themes'>) => adminSiteThemeApi.save(settings),
        onSuccess: ({ data: saved }) => {
            queryClient.setQueryData(queryKey, saved);
            toast.success(t('saved'));
        },
        onError: (err) => {
            const message = apiErrorMessage(err, t('saveFailed'));
            const overlap = /^(\S+) and (\S+) would both show on (\S+)$/.exec(message);
            toast.error(overlap ? t('overlap', { a: nameOf(overlap[1]), b: nameOf(overlap[2]), day: overlap[3] }) : message);
        },
    });

    if (!data) {
        return error
            ? <ErrorState message={apiErrorMessage(error, t('loadFailed'))} onRetry={() => refetch()} />
            : <p className="text-sm text-muted-foreground">{t('loading')}</p>;
    }

    const status = data.manual
        ? t('statusManual', { theme: nameOf(data.manual) })
        : data.showing !== 'default'
            ? t('statusByDate', { theme: nameOf(data.showing) })
            : t('statusNone');

    return (
        <div className="space-y-6">
            <div>
                <h1 className="text-2xl font-bold">{t('title')}</h1>
                <p className="text-sm text-muted-foreground">{t('description')}</p>
            </div>
            <p className="rounded-lg border bg-muted/50 px-4 py-3 text-sm font-medium" role="status">{status}</p>
            <div className="grid gap-4 md:grid-cols-2 2xl:grid-cols-3">
                {data.order.map(toSeason).filter((season) => season !== null).map((season) => (
                    <ThemeCard
                        key={season}
                        season={season}
                        settings={data}
                        busy={save.isPending}
                        onManual={(on) => save.mutate({ manual: on ? season : '', themes: data.themes })}
                        onDays={(days) => save.mutateAsync({ manual: data.manual, themes: { ...data.themes, [season]: days } })}
                    />
                ))}
            </div>
        </div>
    );
}
