'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Crown, Shield, User, UserX } from 'lucide-react';
import { toast } from 'sonner';
import api from '@/lib/api';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Input } from '@/components/ui/Input';
import { RowMenu, type RowMenuItem } from '@/components/ui/RowMenu';
import { organizationApi, organizationError, type OrganizationRole } from '@/lib/organizations';
import type { OrganizationDetail, OrganizationMember } from '@/types';
import { Link } from '@/navigation';
import { RoleBadge } from './RoleBadge';

const RANK: Record<string, number> = { admin: 0, deputy: 1 };
const SHOWN = 100;

/** The members, those who run the organization first, with what the viewer may do to each. */
export function MemberList({ organization }: { organization: OrganizationDetail }) {
    const t = useTranslations('Organization');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { user, refresh } = useAuth();
    const [search, setSearch] = useState('');
    const [limit, setLimit] = useState(SHOWN);
    const isAdmin = !!organization.viewer_is_admin;

    const setRole = useMutation({
        mutationFn: ({ member, role }: { member: OrganizationMember; role: OrganizationRole }) => organizationApi.setRole(organization.id, member.username, role),
        onSuccess: (_, { member, role }) => {
            toast.success(t(`roles.done.${role}`, { username: member.username }));
            queryClient.invalidateQueries({ queryKey: ['organization'] });
            if (member.username === user?.username) void refresh();
        },
        onError: error => toast.error(organizationError(error, t, t('roles.failed'))),
    });
    const kick = useMutation({
        mutationFn: (member: OrganizationMember) => api.post(`/organization/${organization.id}/kick`, { username: member.username }),
        onSuccess: (_, member) => {
            toast.success(t('kicked', { username: member.username }));
            queryClient.invalidateQueries({ queryKey: ['organization'] });
        },
        onError: error => toast.error(organizationError(error, t, t('kickFailed'))),
    });
    const busy = setRole.isPending || kick.isPending;

    const change = async (member: OrganizationMember, role: OrganizationRole) => {
        const own = member.username === user?.username;
        // Handing over everything, or giving up one's own rights, cannot be undone alone.
        if ((role === 'admin' || own) && !await confirm(t(own ? 'roles.confirmOwn' : 'roles.confirmAdmin', { username: member.username }))) return;
        setRole.mutate({ member, role });
    };
    const remove = async (member: OrganizationMember) => {
        if (await confirm(t('kickConfirm', { username: member.username }), { variant: 'danger', confirmText: t('kick') })) kick.mutate(member);
    };
    const actions = (m: OrganizationMember): RowMenuItem[] => {
        const own = m.username === user?.username;
        const roles: RowMenuItem[] = isAdmin ? [
            { label: t('roles.admin'), Icon: Crown, onSelect: () => change(m, 'admin') },
            { label: t('roles.deputy'), Icon: Shield, onSelect: () => change(m, 'deputy') },
            { label: t('roles.member'), Icon: User, onSelect: () => change(m, 'member') },
        ].filter((_, i) => ['admin', 'deputy', 'member'][i] !== m.role) : [];
        const mayRemove = !own && m.role !== 'admin' && (isAdmin || m.role !== 'deputy');
        return mayRemove ? [...roles, { label: t('kickFromOrganization'), Icon: UserX, danger: true, onSelect: () => remove(m) }] : roles;
    };

    const wanted = search.trim().toLowerCase();
    const found = organization.members
        .filter(m => !wanted || m.username.toLowerCase().includes(wanted) || m.display_name?.toLowerCase().includes(wanted))
        .sort((a, b) => (RANK[a.role] ?? 2) - (RANK[b.role] ?? 2) || a.username.localeCompare(b.username));
    return (
        <div className="space-y-3">
            <p className="text-sm text-muted-foreground">{t(isAdmin ? 'roles.explainAdmin' : 'roles.explainDeputy')}</p>
            {organization.members.length > 10 && <Input type="search" value={search} onChange={e => { setSearch(e.target.value); setLimit(SHOWN); }} aria-label={t('findMember')} placeholder={t('findMember')} />}
            <section aria-label={t('members')} className="rounded-xl border bg-card">
                <p role="status" className="border-b bg-muted/30 px-4 py-3 font-medium">{t('membersCount', { count: found.length })}</p>
                <ul className="divide-y">
                    {found.slice(0, limit).map(m => (
                        <li key={m.id} className="flex items-center gap-3 px-4 py-2">
                            <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1 py-1">
                                <Link href={`/user/${m.username}`} prefetch={false} className="font-medium [overflow-wrap:anywhere] hover:text-primary">{m.username}</Link>
                                {m.display_name && m.display_name !== m.username && <span className="text-sm text-muted-foreground [overflow-wrap:anywhere]">{m.display_name}</span>}
                                <RoleBadge role={m.role} />
                            </div>
                            {!busy && <RowMenu label={t('actionsFor', { username: m.username })} items={actions(m)} />}
                        </li>
                    ))}
                    {found.length === 0 && <li className="p-8 text-center text-muted-foreground">{t('noMembersYet')}</li>}
                </ul>
                {found.length > limit && <button type="button" onClick={() => setLimit(n => n + SHOWN)} className="min-h-11 w-full border-t text-sm font-medium text-primary hover:bg-muted/40">{t('showMore')}</button>}
            </section>
        </div>
    );
}
