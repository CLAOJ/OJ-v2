'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Plus, Trash2 } from 'lucide-react';
import api, { apiErrorMessage, type ApiError } from '@/lib/api';
import { adminGroupsApi } from '@/lib/adminApi';
import { BUILT_IN_STYLES } from '@/lib/memberAccess';
import { invalidateAccess, useAdminGroups } from '@/hooks/useAdminGroups';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useNameStyles, type NameStyle, type NameStylesData } from '@/components/providers/NameStyles';
import { conflictOf } from '@/components/admin/GroupEditor';
import { StyledName } from '@/components/admin/StyledName';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Skeleton } from '@/components/ui/Skeleton';
import { TagSelect } from '@/components/ui/TagSelect';
import { hasPerm } from '@/lib/permissions';
import type { Group } from '@/types';

/** `saved` styles keep their key: groups and people refer to it. */
type Row = NameStyle & { id: number; key: string; saved: boolean };

const MARKS = ['bold', 'italic', 'underline', 'strike'] as const;

let nextId = 0;
const toRows = (styles: NameStylesData['styles']): Row[] =>
    Object.entries(styles)
        .sort(([a], [b]) => Number(BUILT_IN_STYLES.includes(b)) - Number(BUILT_IN_STYLES.includes(a)) || a.localeCompare(b))
        .map(([key, s]) => ({ ...s, key, saved: true, id: nextId++ }));

const toStyles = (rows: Row[]) => Object.fromEntries(rows.map(({ key, color, bold, strike, italic, underline, prefix }) =>
    [key.trim(), { color, bold, strike, italic: !!italic, underline: !!underline, prefix }]));

const same = (a: Row[], b: Row[]) => {
    const flat = (rows: Row[]) => JSON.stringify(Object.entries(toStyles(rows)).sort(([x], [y]) => x.localeCompare(y)));
    return a.length === b.length && flat(a) === flat(b);
};

export default function NameStylesAdminPage() {
    const t = useTranslations('Admin.nameStyles');
    const { data, isError, error, refetch, isFetchedAfterMount } = useNameStyles(true);
    // The editor owns unsaved rows, so a failed background refetch keeps them:
    // only a read that never produced data becomes the error panel.
    if (isError && !data) {
        return <ErrorState message={(error as ApiError)?.response?.data?.error || t('loadFailed')} onRetry={() => refetch()} />;
    }
    // Not from an older answer: saving would then undo what others changed.
    if (!data || !isFetchedAfterMount) return <Skeleton className="h-96 rounded-md" />;
    return <NameStylesEditor data={data} />;
}

function NameStylesEditor({ data }: { data: NameStylesData }) {
    const t = useTranslations('Admin.nameStyles');
    const queryClient = useQueryClient();
    const confirm = useConfirm();
    const { user } = useAuth();
    const isSuperuser = !!user?.is_admin;
    const canEdit = hasPerm(user, 'judge.change_miscconfig');
    const groups = useAdminGroups(isSuperuser);
    const [saved, setSaved] = useState<Row[]>(() => toRows(data.styles));
    const [rows, setRows] = useState<Row[]>(saved);
    const [error, setError] = useState('');
    const [version, setVersion] = useState(data.version);
    const dirty = !same(rows, saved);
    useLeaveGuard(dirty, t('leave'));

    const counts: Record<string, number> = {};
    for (const key of Object.values(data.users)) counts[key] = (counts[key] ?? 0) + 1;

    const save = useMutation({
        mutationFn: async (next: Row[]) => {
            const put = (v?: string) => api.put<{ version?: string }>('/admin/name-styles', toStyles(next), { params: { version: v } });
            try {
                return await put(version);
            } catch (err) {
                if (conflictOf(err)?.code !== 'changed') throw err;
                if (!await confirm(t('changedByOther'), { variant: 'danger', title: t('changedTitle'), confirmText: t('overwrite') })) return null;
                return put();
            }
        },
        onSuccess: (res, next) => {
            if (!res) return;
            setVersion(res.data?.version);
            const kept = next.map(r => ({ ...r, key: r.key.trim(), saved: true }));
            setSaved(kept);
            setRows(kept);
            toast.success(t('saved'));
            invalidateAccess(queryClient);
        },
        onError: err => setError((err as { response?: { data?: { code?: string } } }).response?.data?.code === 'style_tied' ? t('tied') : apiErrorMessage(err, t('saveFailed'))),
    });

    const submit = async () => {
        const keys = rows.map(r => r.key.trim());
        const marked = (r: Row) => r.color || r.prefix.trim() || MARKS.some(m => r[m]);
        const plain = rows.find(r => BUILT_IN_STYLES.includes(r.key) && !marked(r));
        if (keys.some(k => !/^[a-z0-9_]{1,10}$/.test(k) || k === 'user' || k === 'none')) return setError(t('badKey'));
        if (new Set(keys).size < keys.length) return setError(t('doubleKey'));
        if (plain) return setError(t('needsMark', { style: plain.key }));
        setError('');
        const removed = saved.filter(r => !keys.includes(r.key)).map(r => r.key);
        if (removed.length > 0) {
            const people = removed.reduce((n, k) => n + (counts[k] ?? 0), 0);
            if (!await confirm(t('confirmRemove', { styles: removed.join(', '), count: people }), { variant: 'danger', confirmText: t('save') })) return;
        }
        save.mutate(rows);
    };

    const update = (id: number, patch: Partial<Row>) => {
        setError('');
        setRows(rs => rs.map(r => (r.id === id ? { ...r, ...patch } : r)));
    };

    return (
        <div className="space-y-6">
            <div>
                <h1 className="text-3xl font-semibold">{t('title')}</h1>
                <p className="mt-1 text-muted-foreground">{t('description')}</p>
            </div>

            {groups.isError && !groups.data && <ErrorState message={t('groupsFailed')} onRetry={() => groups.refetch()} />}

            <ul className="divide-y rounded-md border">
                {rows.map(r => {
                    const builtIn = BUILT_IN_STYLES.includes(r.key) && r.saved;
                    const field = (name: string) => `style-${r.id}-${name}`;
                    return (
                        <li key={r.id} className="space-y-3 bg-card p-4 first:rounded-t-md last:rounded-b-md">
                            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                                <span className="min-w-0 text-lg"><StyledName name={t('exampleName')} look={r} /></span>
                                {r.saved && <code className="text-sm text-muted-foreground">{r.key}</code>}
                                {builtIn && <Badge variant="secondary">{t('builtIn')}</Badge>}
                                {r.saved && <span className="text-sm text-muted-foreground">{t('userCount', { count: counts[r.key] ?? 0 })}</span>}
                                {!builtIn && canEdit && (
                                    <Button variant="ghost" size="icon" className="ml-auto text-destructive hover:text-destructive"
                                        aria-label={t('removeNamed', { style: r.key || t('newStyle') })} onClick={() => setRows(rs => rs.filter(x => x.id !== r.id))}>
                                        <Trash2 className="h-4 w-4" />
                                    </Button>
                                )}
                            </div>
                            {builtIn && <p className="text-sm text-muted-foreground">{t(`builtInHint.${r.key}`)}</p>}
                            <fieldset disabled={!canEdit} className="flex flex-wrap items-end gap-x-6 gap-y-3">
                                {!r.saved && (
                                    <div className="space-y-1.5">
                                        <Label htmlFor={field('key')}>{t('key')}</Label>
                                        <Input id={field('key')} value={r.key} maxLength={10} className="w-36 font-mono" aria-describedby={field('key-hint')}
                                            onChange={e => update(r.id, { key: e.target.value.toLowerCase() })} />
                                        <p id={field('key-hint')} className="text-xs text-muted-foreground">{t('keyHint')}</p>
                                    </div>
                                )}
                                <div className="space-y-1.5">
                                    <Label htmlFor={field('color')}>{t('color')}</Label>
                                    <div className="flex h-10 items-center gap-2">
                                        <input
                                            id={field('color')}
                                            type="color"
                                            value={r.color || '#000000'}
                                            onChange={e => update(r.id, { color: e.target.value })}
                                            className={`h-10 w-12 cursor-pointer rounded border bg-transparent ${r.color ? '' : 'opacity-25'}`}
                                        />
                                        {r.color ? (
                                            <Button variant="ghost" size="sm" onClick={() => update(r.id, { color: '' })}>{t('clearColor')}</Button>
                                        ) : <span className="text-sm text-muted-foreground">{t('noColor')}</span>}
                                    </div>
                                </div>
                                <div className="space-y-1.5">
                                    <Label htmlFor={field('prefix')}>{t('prefix')}</Label>
                                    <Input id={field('prefix')} value={r.prefix} maxLength={8} className="w-24" onChange={e => update(r.id, { prefix: e.target.value })} />
                                </div>
                                <div className="flex flex-wrap gap-x-4">
                                    {MARKS.map(m => (
                                        <label key={m} className="flex min-h-10 cursor-pointer items-center gap-2 text-sm">
                                            <input type="checkbox" className="h-4 w-4" checked={!!r[m]} onChange={e => update(r.id, { [m]: e.target.checked })} />
                                            {t(m)}
                                        </label>
                                    ))}
                                </div>
                            </fieldset>
                            {!builtIn && isSuperuser && (r.saved
                                ? groups.data && <StyleGroups style={r.key} groups={groups.data} />
                                : <p className="text-sm text-muted-foreground">{t('groupsAfterSave')}</p>)}
                        </li>
                    );
                })}
            </ul>

            {canEdit && <div className="sticky bottom-0 z-10 space-y-2 border-t bg-background py-3">
                {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
                <div className="flex flex-wrap items-center gap-2">
                    <Button variant="outline" onClick={() => setRows(rs => [...rs, { id: nextId++, key: '', saved: false, color: '', bold: false, strike: false, italic: false, underline: false, prefix: '' }])}>
                        <Plus className="mr-2 h-4 w-4" />
                        {t('add')}
                    </Button>
                    <Button onClick={submit} loading={save.isPending} disabled={!dirty}>{t('save')}</Button>
                    {dirty && <span role="status" className="text-sm text-muted-foreground">{t('unsaved')}</span>}
                </div>
            </div>}
        </div>
    );
}

/** The groups whose members show the style. Saved at once, apart from the looks. */
function StyleGroups({ style, groups }: { style: string; groups: Group[] }) {
    const t = useTranslations('Admin.nameStyles');
    const queryClient = useQueryClient();
    const confirm = useConfirm();
    const tied = groups.filter(g => g.name_style === style).map(g => g.id);
    const save = useMutation({
        mutationFn: async (ids: number[]) => {
            // A group has one style: say so before it changes to this one.
            const taken = groups.filter(g => ids.includes(g.id) && g.name_style && g.name_style !== style);
            if (taken.length > 0 && !await confirm(t('confirmMove', { group: taken[0].name, from: taken[0].name_style, to: style }))) return false;
            try {
                await adminGroupsApi.setStyleGroups(style, ids);
            } catch (err) {
                const conflict = conflictOf(err);
                if (conflict?.code !== 'style_in_use') throw err;
                if (!await confirm(t('confirmInUse', { count: conflict.count ?? 0, names: (conflict.usernames ?? []).join(', ') }))) return false;
                await adminGroupsApi.setStyleGroups(style, ids, true);
            }
            return true;
        },
        onSuccess: async done => {
            if (!done) return;
            toast.success(t('groupsSaved'));
            invalidateAccess(queryClient);
        },
        onError: err => toast.error(apiErrorMessage(err, t('saveFailed'))),
    });
    return (
        <fieldset disabled={save.isPending} className="max-w-md space-y-1.5">
            <Label htmlFor={`style-groups-${style}`}>{t('groups')}</Label>
            <TagSelect
                id={`style-groups-${style}`}
                options={groups.map(g => ({ id: g.id, label: g.name }))}
                value={save.isPending ? save.variables : tied}
                onChange={ids => save.mutate(ids)}
                placeholder={t('addGroup')}
                removeLabel={name => t('removeGroup', { name })}
            />
            <p className="text-xs text-muted-foreground">{tied.length > 0 ? t('groupsTied') : t('groupsFree')}</p>
        </fieldset>
    );
}
