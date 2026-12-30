'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { CalendarCheck, CalendarPlus } from 'lucide-react';
import { toast } from 'sonner';
import api from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';
import { joinNotice, type ContestRules, type JoinNotice } from '@/lib/contestJoin';
import { Button } from '@/components/ui/Button';
import { JoinContestDialog } from '@/components/contests/JoinContestDialog';
import { InvitationAnswer, invitedBy } from '@/components/organization/InvitationAnswer';

interface Row { title: string; message: string; link: string; read: boolean }

/** What a contest notification offers: null when there is nothing to register for. */
export function registrationOf(n: Row): { key: string; name: string; registered: boolean } | null {
    if (n.title !== '@ratedContest' && n.title !== '@organizationContest') return null;
    try {
        const { name, open, registered } = JSON.parse(n.message);
        const key = /^\/contest\/([^/#?]+)/.exec(n.link)?.[1];
        return key && open ? { key, name, registered: !!registered } : null;
    } catch {
        return null;
    }
}

function Register({ contestKey, name, registered, onDone }: { contestKey: string; name: string; registered: boolean; onDone: () => void }) {
    const t = useTranslations('Contest');
    const queryClient = useQueryClient();
    const [notice, setNotice] = useState<JoinNotice | null>(null);
    const register = useMutation({
        // The rules are only needed by who registers, so they are read now.
        mutationFn: async (warned: boolean) => {
            const warning = warned ? null : joinNotice((await api.get<ContestRules>(`/contest/${contestKey}`)).data);
            if (!warning) await api.post(`/contest/${contestKey}/register`);
            return warning;
        },
        onSuccess: warning => {
            setNotice(warning);
            if (warning) return;
            toast.success(t('registeredToast'));
            onDone();
            for (const key of [['notifications'], ['contest', contestKey], ['contests']]) queryClient.invalidateQueries({ queryKey: key });
        },
        onError: error => toast.error(apiErrorMessage(error, t('registerFailed'))),
    });
    if (registered) {
        return <p className="inline-flex min-h-10 items-center gap-2 text-sm font-medium text-success"><CalendarCheck size={16} aria-hidden />{t('registered')}</p>;
    }
    return (
        <>
            <Button type="button" className="min-h-10" disabled={register.isPending} onClick={() => register.mutate(false)}><CalendarPlus size={16} aria-hidden />{t('register')}</Button>
            {notice && <JoinContestDialog name={name} notice={notice} registering onClose={() => setNotice(null)} onConfirm={() => register.mutate(true)} />}
        </>
    );
}

/** What can be done about a notification without opening it. */
export function NotificationActions({ notification, onRead }: { notification: Row; onRead: () => void }) {
    const organization = invitedBy(notification);
    const contest = registrationOf(notification);
    if (!organization && !contest) return null;
    return (
        <div className="mt-2">
            {organization && <InvitationAnswer organizationId={organization} onRefused={onRead} />}
            {contest && <Register contestKey={contest.key} name={contest.name} registered={contest.registered} onDone={onRead} />}
        </div>
    );
}
