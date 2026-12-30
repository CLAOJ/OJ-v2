'use client';

import { useEffect, useId, useMemo, useState } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { AlertTriangle, ChevronDown } from 'lucide-react';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { cn } from '@/lib/utils';
import type { PermissionInfo, PermissionObject } from '@/types';
import { hiddenCount, levelOf, matches, newIn, permissionRows, specialsOn, withLevel, type PermissionRow } from '@/lib/permissionLevels';

interface PermissionPickerProps {
    objects: PermissionObject[];
    permissions: PermissionInfo[];
    value: number[];
    onChange: (ids: number[]) => void;
    disabled?: boolean;
    /** New permissions that wait for a decision. */
    waiting?: number[];
    onDismiss?: (ids: number[]) => void;
}

/** The codename without its app, as the names are stored: a dot would be a path there. */
const bare = (p: PermissionInfo) => p.codename.slice(p.codename.indexOf('.') + 1);

type Names = { perm?: Record<string, string>; object?: Record<string, string> };

/** Names of the other language, so that the search finds them too. Loaded once somebody searches. */
function useOtherNames(wanted: boolean): Names {
    const locale = useLocale();
    const [names, setNames] = useState<Names>({});
    useEffect(() => {
        if (!wanted) return;
        let current = true;
        const load = locale === 'vi' ? import('@/i18n/en.json') : import('@/i18n/vi.json');
        load.then(m => { if (current) setNames((m.default as unknown as { Permissions: Names }).Permissions); })
            .catch(() => { /* the search then knows one language */ });
        return () => { current = false; };
    }, [wanted, locale]);
    return names;
}

/** One level for each object, and single permissions in the opened row. */
export function PermissionPicker({ objects, permissions, value, onChange, disabled, waiting = [], onDismiss }: PermissionPickerProps) {
    const t = useTranslations('Permissions');
    const id = useId();
    const [term, setTerm] = useState('');
    const [onlyOn, setOnlyOn] = useState(false);
    const [open, setOpen] = useState<string[]>([]);
    const other = useOtherNames(term !== '');

    const rows = useMemo(() => permissionRows(objects, permissions), [objects, permissions]);
    const selected = useMemo(() => new Set(value), [value]);
    const nameOf = (p: PermissionInfo) => t.has(`perm.${bare(p)}`) ? t(`perm.${bare(p)}`) : p.name;

    const searching = term.trim() !== '';
    const objectMatches = (row: PermissionRow) => matches(term, [t(`object.${row.key}`), other.object?.[row.key] ?? '']);
    const permMatches = (p: PermissionInfo) => matches(term, [nameOf(p), other.perm?.[bare(p)] ?? '', p.codename]);
    const shown = rows.filter(row =>
        (!onlyOn || row.perms.some(p => selected.has(p.id))) &&
        (!searching || objectMatches(row) || row.perms.some(permMatches)));
    const areas = [...new Set(shown.map(r => r.area))];
    const hidden = hiddenCount(rows, value);

    const toggle = (permId: number) =>
        onChange(selected.has(permId) ? value.filter(v => v !== permId) : [...value, permId]);

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-3">
                <Input
                    type="search"
                    value={term}
                    onChange={e => setTerm(e.target.value)}
                    placeholder={t('search')}
                    aria-label={t('search')}
                    className="min-w-0 flex-1 basis-56"
                />
                <label className="flex min-h-10 cursor-pointer items-center gap-2 text-sm">
                    <input type="checkbox" className="h-4 w-4" checked={onlyOn} onChange={e => setOnlyOn(e.target.checked)} />
                    {t('onlyOn')}
                </label>
            </div>

            {shown.length === 0 && (
                <p role="status" className="py-6 text-center text-sm text-muted-foreground">
                    {searching ? t('noMatch') : onlyOn ? t('nothingOn') : t('none')}
                </p>
            )}

            {areas.map(area => (
                <section key={area} aria-labelledby={`${id}-${area}`}>
                    <h4 id={`${id}-${area}`} className="mb-1 text-sm font-semibold text-muted-foreground">{t(`area.${area}`)}</h4>
                    <ul className="divide-y rounded-md border">
                        {shown.filter(r => r.area === area).map(row => {
                            // A match inside a row opens it, or it would not be seen.
                            const expanded = open.includes(row.key) || (searching && !objectMatches(row));
                            return (
                                <Row
                                    key={row.key}
                                    row={row}
                                    selected={selected}
                                    expanded={expanded}
                                    disabled={disabled}
                                    waiting={waiting}
                                    onGrant={ids => onChange([...value, ...ids])}
                                    onDismiss={onDismiss}
                                    nameOf={nameOf}
                                    onLevel={level => onChange(withLevel(row, value, level))}
                                    onToggle={toggle}
                                    onExpand={() => setOpen(o => expanded ? o.filter(k => k !== row.key) : [...o, row.key])}
                                />
                            );
                        })}
                    </ul>
                </section>
            ))}

            {hidden > 0 && <p className="text-xs text-muted-foreground">{t('hidden', { count: hidden })}</p>}
        </div>
    );
}

function Row({ row, selected, expanded, disabled, waiting, onGrant, onDismiss, nameOf, onLevel, onToggle, onExpand }: {
    row: PermissionRow;
    selected: ReadonlySet<number>;
    expanded: boolean;
    disabled?: boolean;
    waiting: number[];
    onGrant: (ids: number[]) => void;
    onDismiss?: (ids: number[]) => void;
    nameOf: (p: PermissionInfo) => string;
    onLevel: (level: number) => void;
    onToggle: (id: number) => void;
    onExpand: () => void;
}) {
    const t = useTranslations('Permissions');
    const id = useId();
    const level = levelOf(row, selected, waiting);
    const fresh = newIn(row, selected, waiting);
    const freshIds = fresh.map(p => p.id);
    const specials = specialsOn(row, selected);
    const object = t(`object.${row.key}`);
    const ordinary = row.perms.filter(p => p.level > 0).sort((a, b) => a.level - b.level);
    const special = row.perms.filter(p => p.level === 0);

    return (
        <li className="px-3 py-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                <button
                    type="button"
                    onClick={onExpand}
                    aria-expanded={expanded}
                    aria-controls={`${id}-more`}
                    className="flex min-h-10 min-w-0 flex-1 basis-44 items-center gap-2 text-left text-sm font-medium hover:text-primary"
                >
                    <ChevronDown aria-hidden className={cn('h-4 w-4 shrink-0 text-muted-foreground transition-transform', !expanded && '-rotate-90')} />
                    <span className="min-w-0">{object}</span>
                    {level === 'custom' && <Badge variant="outline">{t('level.custom')}</Badge>}
                    {fresh.length > 0 && <Badge variant="warning">{t('new.mark')}</Badge>}
                </button>
                <div role="radiogroup" aria-label={t('levelOf', { object })} className="flex shrink-0 rounded-md border p-0.5">
                    {[{ value: 0, name: 'none' }, ...row.levels].map(l => (
                        <label
                            key={l.value}
                            className={cn(
                                'flex min-h-10 min-w-10 cursor-pointer items-center justify-center rounded px-3 text-sm sm:min-h-8',
                                'has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring',
                                level === l.value
                                    ? l.value === 0 ? 'bg-muted font-medium' : 'bg-primary font-medium text-primary-foreground'
                                    : 'text-muted-foreground hover:text-foreground',
                                disabled && 'cursor-not-allowed opacity-70',
                            )}
                        >
                            <input
                                type="radio"
                                name={id}
                                className="sr-only"
                                checked={level === l.value}
                                disabled={disabled}
                                onChange={() => onLevel(l.value)}
                            />
                            {t(`level.${l.name}`)}
                        </label>
                    ))}
                </div>
            </div>
            {fresh.length > 0 && (
                <div className="mb-1 ml-6 flex flex-wrap items-center gap-2 text-sm">
                    <span className="min-w-0 flex-1 basis-48">{t('new.text', { count: fresh.length, names: fresh.map(nameOf).join(', ') })}</span>
                    {onDismiss && !disabled && (
                        <span className="flex shrink-0 gap-2">
                            <Button type="button" size="sm" variant="outline" aria-label={t('new.grantNamed', { object })} onClick={() => onGrant(freshIds)}>{t('new.grant')}</Button>
                            <Button type="button" size="sm" variant="ghost" aria-label={t('new.dismissNamed', { object })} onClick={() => onDismiss(freshIds)}>{t('new.dismiss')}</Button>
                        </span>
                    )}
                </div>
            )}
            {!expanded && specials.length > 0 && (
                <p className="pb-1 pl-6 text-xs text-muted-foreground">
                    {t('specialOn', { names: specials.map(nameOf).join(', ') })}
                </p>
            )}
            {expanded && (
                <div id={`${id}-more`} className="space-y-3 pb-2 pl-6 pt-1">
                    {[{ title: t('ordinary'), perms: ordinary }, { title: t('special'), perms: special }].map(part => part.perms.length > 0 && (
                        <fieldset key={part.title}>
                            <legend className="text-xs font-medium text-muted-foreground">{part.title}</legend>
                            {part.perms.map(p => (
                                <label key={p.id} className="flex min-h-10 cursor-pointer items-center gap-2 text-sm sm:min-h-8">
                                    <input
                                        type="checkbox"
                                        className="h-4 w-4 shrink-0"
                                        checked={selected.has(p.id)}
                                        disabled={disabled}
                                        onChange={() => onToggle(p.id)}
                                    />
                                    <span className="min-w-0">
                                        {nameOf(p)}
                                        {p.danger && (
                                            <span className="ml-2 inline-flex items-center gap-1 text-xs text-destructive">
                                                <AlertTriangle aria-hidden className="h-3 w-3" />{t('danger')}
                                            </span>
                                        )}
                                        {p.needs_admin && <span className="ml-2 text-xs text-muted-foreground">{t('needsAdmin')}</span>}
                                    </span>
                                </label>
                            ))}
                        </fieldset>
                    ))}
                </div>
            )}
        </li>
    );
}

/** What the chosen permissions amount to, in one line. */
export function PermissionSummary({ objects, permissions, value, waiting }: Pick<PermissionPickerProps, 'objects' | 'permissions' | 'value' | 'waiting'>) {
    const t = useTranslations('Permissions');
    const selected = new Set(value);
    const parts = permissionRows(objects, permissions).flatMap(row => {
        const level = levelOf(row, selected, waiting);
        const special = specialsOn(row, selected).length;
        if (level === 0 && special === 0) return [];
        const name = level === 'custom' ? 'custom' : row.levels.find(l => l.value === level)?.name;
        return [[
            t(`object.${row.key}`) + (name ? `: ${t(`level.${name}`).toLowerCase()}` : ''),
            special > 0 && t('specialCount', { count: special }),
        ].filter(Boolean).join(' ')];
    });
    return <>{parts.length > 0 ? parts.join(' · ') : t('nothing')}</>;
}
