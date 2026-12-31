'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { AlertTriangle, ChevronDown } from 'lucide-react';
import { useAdminGroups, useAdminPermissions } from '@/hooks/useAdminGroups';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useNameStyles } from '@/components/providers/NameStyles';
import { PermissionPicker } from '@/components/admin/PermissionPicker';
import { StyledName } from '@/components/admin/StyledName';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Label } from '@/components/ui/Label';
import { Skeleton } from '@/components/ui/Skeleton';
import { Switch } from '@/components/ui/Switch';
import { cn } from '@/lib/utils';
import {
    allowedStyles, automaticStyle, AUTOMATIC, needsAdmin, NO_STYLE, proposedStaff, type AccessDraft,
} from '@/lib/memberAccess';
import type { AdminUserDetail } from '@/types';

interface UserAccessTabProps {
    detail: AdminUserDetail;
    /** The draft as the form opened. */
    first: AccessDraft;
    draft: AccessDraft;
    onChange: (draft: AccessDraft) => void;
    isSuperuser: boolean;
    isSelf: boolean;
}

/**
 * Everything that decides what a person may do, and the style of the name:
 * superuser, groups, admin area access, name style, permissions for them alone.
 */
export function UserAccessTab({ detail, first, draft, onChange, isSuperuser, isSelf }: UserAccessTabProps) {
    const t = useTranslations('Admin.users.access');
    const confirm = useConfirm();
    const groupsQuery = useAdminGroups(isSuperuser);
    const permsQuery = useAdminPermissions(isSuperuser);
    const [showPermissions, setShowPermissions] = useState(first.permission_ids.length > 0);
    /** The style that was taken back because its group is gone. */
    const [droppedStyle, setDroppedStyle] = useState('');

    if (!isSuperuser) {
        return <NameStyleChoice detail={detail} draft={draft} onChange={onChange} options={detail.name_style_options ?? []} automatic={undefined} />;
    }
    if ((groupsQuery.isError && !groupsQuery.data) || (permsQuery.isError && !permsQuery.data)) {
        return (
            <ErrorState
                message={t('loadFailed')}
                onRetry={() => { if (groupsQuery.isError) groupsQuery.refetch(); if (permsQuery.isError) permsQuery.refetch(); }}
            />
        );
    }
    if (!groupsQuery.data || !permsQuery.data) return <Skeleton className="h-72 rounded-md" />;

    const groups = groupsQuery.data;
    const { permissions, objects } = permsQuery.data;
    const needs = needsAdmin(draft, groups, permissions);
    const changedAccess = !draft.is_superuser && draft.is_staff !== first.is_staff;
    const sources = groups.filter(g => g.needs_admin && draft.group_ids.includes(g.id)).map(g => g.name);
    const waiting = (detail.new_permission_ids ?? []).filter(id => !draft.dismissed.includes(id));
    const reason = sources.length > 0 ? sources.join(', ') : t('ownPermissions');

    /** Groups or permissions: access follows what they need, and a style that is no longer allowed goes. */
    const changeRights = (patch: Partial<AccessDraft>) => {
        const next = { ...draft, ...patch };
        if (!next.is_superuser && needsAdmin(next, groups, permissions) !== needs) {
            next.is_staff = proposedStaff(first, next, groups, permissions);
        }
        // Only a style of a group can go this way; the server knows a style that no list has.
        const owned = groups.some(g => g.name_style === next.name_style);
        if (owned && allowedStyles([next.name_style], groups, next.group_ids).length === 0) {
            setDroppedStyle(next.name_style);
            next.name_style = AUTOMATIC;
        } else setDroppedStyle('');
        onChange(next);
    };

    const setSuperuser = async (on: boolean) => {
        const ok = await confirm(t(on ? 'confirmGive' : 'confirmTake', { username: detail.username }), {
            variant: 'warning',
            title: t('superuser'),
        });
        if (!ok) return;
        onChange({ ...draft, is_superuser: on, is_staff: on || needs });
    };

    return (
        <div className="space-y-6">
            <section className="space-y-1">
                <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
                    <Label htmlFor="user-superuser">{t('superuser')}</Label>
                    <Switch id="user-superuser" checked={draft.is_superuser} disabled={isSelf} aria-describedby="user-superuser-hint" onCheckedChange={setSuperuser} />
                </div>
                <p id="user-superuser-hint" className="text-xs text-muted-foreground">{isSelf ? t('superuserSelf') : t('superuserHint')}</p>
            </section>

            <fieldset>
                <legend className="mb-2 text-sm font-medium">{t('groups')}</legend>
                {groups.length === 0 ? <p className="text-sm text-muted-foreground">{t('noGroups')}</p> : (
                    <div className="grid gap-2 sm:grid-cols-2">
                        {groups.map(g => {
                            const on = draft.group_ids.includes(g.id);
                            return (
                                <label
                                    key={g.id}
                                    className={cn(
                                        'flex min-h-10 cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring',
                                        on ? 'border-primary bg-primary/10' : 'hover:bg-muted/50',
                                    )}
                                >
                                    <input
                                        type="checkbox"
                                        className="h-4 w-4 shrink-0"
                                        checked={on}
                                        onChange={() => changeRights({ group_ids: on ? draft.group_ids.filter(id => id !== g.id) : [...draft.group_ids, g.id] })}
                                    />
                                    <span className="min-w-0 break-words">{g.name}</span>
                                </label>
                            );
                        })}
                    </div>
                )}
            </fieldset>

            <section className="space-y-2">
                <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
                    <Label htmlFor="user-staff">{t('staff')}</Label>
                    <Switch
                        id="user-staff"
                        checked={draft.is_superuser || draft.is_staff}
                        disabled={draft.is_superuser}
                        aria-describedby="user-staff-note"
                        onCheckedChange={is_staff => onChange({ ...draft, is_staff })}
                    />
                </div>
                <div id="user-staff-note" aria-live="polite" className="text-sm">
                    {draft.is_superuser ? <p className="text-xs text-muted-foreground">{t('staffSuperuser')}</p>
                        : draft.is_staff !== needs ? (
                            <div className="flex flex-wrap items-center gap-2 rounded-md border border-warning/40 bg-warning/10 px-3 py-2">
                                <AlertTriangle aria-hidden className="h-4 w-4 shrink-0 text-warning" />
                                <span className="min-w-0 flex-1 basis-48">{needs ? t('staffMissing', { reason }) : t('staffExtra')}</span>
                                <Button type="button" size="sm" variant="outline" onClick={() => onChange({ ...draft, is_staff: needs })}>
                                    {needs ? t('staffGive') : t('staffTake')}
                                </Button>
                            </div>
                        ) : changedAccess ? (
                            <p className="rounded-md bg-muted px-3 py-2">{needs ? t('staffTurnedOn', { reason }) : t('staffTurnedOff')}</p>
                        ) : <p className="text-xs text-muted-foreground">{needs ? t('staffNeeded', { reason }) : t('staffNotNeeded')}</p>}
                </div>
            </section>

            <NameStyleChoice
                detail={detail}
                draft={draft}
                onChange={d => { setDroppedStyle(''); onChange(d); }}
                options={undefined}
                automatic={automaticStyle(draft.is_superuser, groups, draft.group_ids)}
                allowed={styles => allowedStyles(styles, groups, draft.group_ids)}
                note={droppedStyle ? t('styleDropped', { style: droppedStyle }) : undefined}
            />

            <section className="space-y-2">
                <button
                    type="button"
                    aria-expanded={showPermissions}
                    aria-controls="user-own-permissions"
                    onClick={() => setShowPermissions(v => !v)}
                    className="flex min-h-10 items-center gap-2 text-left text-sm font-medium hover:text-primary"
                >
                    <ChevronDown aria-hidden className={cn('h-4 w-4 transition-transform', !showPermissions && '-rotate-90')} />
                    {t('permissions', { count: draft.permission_ids.length })}
                </button>
                {showPermissions && (
                    <div id="user-own-permissions" className="space-y-3">
                        <p className="text-xs text-muted-foreground">{t('permissionsHint')}</p>
                        <PermissionPicker
                            objects={objects}
                            permissions={permissions}
                            value={draft.permission_ids}
                            onChange={permission_ids => changeRights({ permission_ids })}
                            waiting={waiting}
                            onDismiss={ids => onChange({ ...draft, dismissed: [...draft.dismissed, ...ids] })}
                        />
                    </div>
                )}
            </section>
        </div>
    );
}

function NameStyleChoice({ detail, draft, onChange, options, allowed, automatic, note }: {
    detail: AdminUserDetail;
    draft: AccessDraft;
    onChange: (draft: AccessDraft) => void;
    /** Fixed styles to choose from, or `allowed` to pick them out of all. */
    options?: string[];
    allowed?: (styles: string[]) => string[];
    /** What "Automatic" shows; undefined when the viewer cannot know. */
    automatic?: string;
    note?: string;
}) {
    const t = useTranslations('Admin.users.access');
    const { data } = useNameStyles();
    const styles = data?.styles ?? {};
    const name = detail.username;

    if (detail.name_style_locked) {
        return (
            <section className="space-y-2">
                <h3 className="text-sm font-medium">{t('nameStyle')}</h3>
                <p className="rounded-md border px-3 py-2 text-sm">
                    <StyledName name={name} look={styles[detail.name_style_locked]} rating={detail.rating} />
                    <span className="ml-2 text-muted-foreground">
                        {t(detail.name_style_locked === 'banned' ? 'styleBanned' : 'styleRestricted')}
                    </span>
                </p>
            </section>
        );
    }

    const keys = [...new Set([...(options ?? allowed?.(Object.keys(styles)) ?? []), draft.name_style])]
        .filter(k => k !== AUTOMATIC && k !== NO_STYLE).sort();
    const choices = [
        { value: AUTOMATIC, label: t('styleAutomatic'), look: automatic ? styles[automatic] : undefined, preview: automatic !== undefined },
        { value: NO_STYLE, label: t('styleNone'), look: undefined, preview: true },
        ...keys.map(k => ({ value: k, label: k, look: styles[k], preview: true })),
    ];
    return (
        <fieldset className="space-y-2">
            <legend className="mb-2 text-sm font-medium">{t('nameStyle')}</legend>
            <div className="grid gap-2 sm:grid-cols-2">
                {choices.map(c => (
                    <label
                        key={c.value}
                        className={cn(
                            'flex min-h-10 cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring',
                            draft.name_style === c.value ? 'border-primary bg-primary/10' : 'hover:bg-muted/50',
                        )}
                    >
                        <input
                            type="radio"
                            name="user-name-style"
                            className="h-4 w-4 shrink-0"
                            checked={draft.name_style === c.value}
                            onChange={() => onChange({ ...draft, name_style: c.value })}
                        />
                        <span className="text-muted-foreground">{c.label}</span>
                        {c.preview && <span className="ml-auto min-w-0 truncate"><StyledName name={name} look={c.look} rating={detail.rating} /></span>}
                    </label>
                ))}
            </div>
            {note && <p role="status" className="text-sm text-muted-foreground">{note}</p>}
        </fieldset>
    );
}
