'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { ChevronDown } from 'lucide-react';
import { useAdminGroups, useAdminPermissions } from '@/hooks/useAdminGroups';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useNameStyles } from '@/components/providers/NameStyles';
import { PermissionPicker } from '@/components/admin/PermissionPicker';
import { StyledName } from '@/components/admin/StyledName';
import { ErrorState } from '@/components/ui/ErrorState';
import { Label } from '@/components/ui/Label';
import { Skeleton } from '@/components/ui/Skeleton';
import { Switch } from '@/components/ui/Switch';
import { cn } from '@/lib/utils';
import {
    allowedStyles, automaticStyle, AUTOMATIC, NO_STYLE, type AccessDraft,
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
 * superuser, groups, name style, permissions for them alone.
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
    const waiting = (detail.new_permission_ids ?? []).filter(id => !draft.dismissed.includes(id));

    /** Groups or permissions: a style that is no longer allowed goes. */
    const changeRights = (patch: Partial<AccessDraft>) => {
        const next = { ...draft, ...patch };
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
        onChange({ ...draft, is_superuser: on });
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
