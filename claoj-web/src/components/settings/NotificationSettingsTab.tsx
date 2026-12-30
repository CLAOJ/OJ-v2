'use client';

import { useId } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Bell } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { Switch } from '@/components/ui/Switch';
import api from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';

type Preferences = Record<string, boolean>;

const KEY = ['notifications', 'preferences'];

/** The kinds by group; a kind is the name of its switch without "web_on_". */
export const NOTIFICATION_GROUPS = [
    { group: 'contests', kinds: ['rated_contest', 'organization_contest', 'contest_reminder', 'contest_start', 'contest_moved', 'rating', 'contest_score'] },
    { group: 'posts', kinds: ['official_post', 'organization_post', 'comment_reply', 'post_comment', 'site_update'] },
    { group: 'account', kinds: ['invitation_reminder', 'ticket_reply', 'streak_reminder'] },
] as const;

function Row({ kind, on, onChange }: { kind: string; on: boolean; onChange?: (on: boolean) => void }) {
    const t = useTranslations('Settings');
    const id = useId();
    return (
        <li className="flex items-center justify-between gap-4 p-4">
            <div className="min-w-0 space-y-1">
                <p id={id} className="text-sm font-medium">{t(`notify.${kind}.title`)}</p>
                <p id={`${id}-when`} className="text-sm text-muted-foreground">{t(`notify.${kind}.when`)}</p>
            </div>
            {onChange
                ? <Switch checked={on} onCheckedChange={onChange} aria-labelledby={id} aria-describedby={`${id}-when`} />
                : <span className="shrink-0 text-sm font-medium text-muted-foreground">{t('notify.always')}</span>}
        </li>
    );
}

export default function NotificationSettingsTab() {
    const t = useTranslations('Settings');
    const queryClient = useQueryClient();
    const { data, isLoading, refetch } = useQuery<Preferences>({
        queryKey: KEY,
        queryFn: async () => (await api.get<Preferences>('/notifications/preferences')).data,
    });
    const update = useMutation({
        mutationFn: (change: Preferences) => api.patch('/notifications/preferences', change),
        onMutate: async change => {
            await queryClient.cancelQueries({ queryKey: KEY });
            queryClient.setQueryData<Preferences>(KEY, old => ({ ...old, ...change }));
        },
        onError: (error, change) => {
            toast.error(apiErrorMessage(error, t('notify.failed')));
            const back = Object.fromEntries(Object.entries(change).map(([name, on]) => [name, !on]));
            queryClient.setQueryData<Preferences>(KEY, old => ({ ...old, ...back }));
        },
    });
    return (
        <section className="space-y-6">
            <div className="space-y-1">
                <h2 className="flex items-center gap-2 font-bold text-primary"><Bell size={18} aria-hidden />{t('notificationPreferences')}</h2>
                <p className="text-sm text-muted-foreground">{t('notificationPreferencesDesc')}</p>
            </div>
            {isLoading ? <Skeleton className="h-96 w-full rounded-md" />
                : !data ? <ErrorState message={t('notify.loadFailed')} onRetry={() => refetch()} />
                    : NOTIFICATION_GROUPS.map(({ group, kinds }) => (
                        <div key={group} className="space-y-2">
                            <h3 id={`notify-${group}`} className="text-sm font-semibold">{t(`notify.groups.${group}`)}</h3>
                            <ul aria-labelledby={`notify-${group}`} className="divide-y rounded-md border">
                                {kinds.map(kind => (
                                    <Row key={kind} kind={kind} on={data[`web_on_${kind}`] ?? true}
                                        onChange={kind === 'contest_moved' ? undefined : on => update.mutate({ [`web_on_${kind}`]: on })} />
                                ))}
                            </ul>
                        </div>
                    ))}
        </section>
    );
}
