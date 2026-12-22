'use client';

import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Loader2 } from 'lucide-react';
import { toast } from 'sonner';
import api, { apiErrorMessage } from '@/lib/api';
import { formatDate } from '@/lib/date';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';

type ConnectedApp = {
    id: number;
    app: { name: string; website: string };
    scopes: string[];
    created_at: string;
    last_used: string;
};

/** What the scopes mean to the user, as keys of OAuthConsent.sees. */
function seenKeys(scopes: string[]): string[] {
    if (scopes.includes('claoj:full')) return ['full'];
    const keys = ['profile', 'email'].filter((scope) => scopes.includes(scope));
    return keys.length > 0 ? keys : ['openid'];
}

/** Apps the user let use their CLAOJ account ("Sign in with CLAOJ"). */
export default function ConnectedAppsSettingsTab() {
    const t = useTranslations('Settings');
    const tConsent = useTranslations('OAuthConsent');
    const confirm = useConfirm();
    const queryClient = useQueryClient();

    const { data: apps, error } = useQuery({
        queryKey: ['oauth-grants'],
        queryFn: async () => (await api.get<{ data: ConnectedApp[] }>('/oauth/grants')).data.data,
    });

    const remove = useMutation({
        mutationFn: (id: number) => api.delete(`/oauth/grants/${id}`),
        onSuccess: () => { toast.success(t('connectedAppsRemoved')); },
        onError: (err) => { toast.error(apiErrorMessage(err, t('connectedAppsRemoveFailed'))); },
        onSettled: () => queryClient.invalidateQueries({ queryKey: ['oauth-grants'] }),
    });

    const handleRemove = async (app: ConnectedApp) => {
        if (await confirm(t('connectedAppsRemoveConfirm', { app: app.app.name }))) remove.mutate(app.id);
    };

    return (
        <section className="space-y-6">
            <div className="space-y-2">
                <h2 className="text-2xl font-semibold">{t('connectedApps')}</h2>
                <p className="text-sm text-muted-foreground">{t('connectedAppsDesc')}</p>
            </div>
            {error ? (
                <p role="alert" className="text-sm text-destructive">{apiErrorMessage(error, t('connectedAppsLoadFailed'))}</p>
            ) : !apps ? (
                <Loader2 className="mx-auto h-6 w-6 animate-spin text-muted-foreground" />
            ) : apps.length === 0 ? (
                <p className="text-sm text-muted-foreground">{t('connectedAppsEmpty')}</p>
            ) : (
                <ul className="divide-y rounded-md border">
                    {apps.map((app) => (
                        <li key={app.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
                            <div className="min-w-0 space-y-1 text-sm">
                                <h3 className="font-medium break-words">{app.app.name}</h3>
                                <a href={app.app.website} target="_blank" rel="noopener noreferrer nofollow" className="block break-all text-primary hover:underline">
                                    {app.app.website}
                                </a>
                                <ul className="text-muted-foreground">
                                    {seenKeys(app.scopes).map((key) => <li key={key}>{tConsent(`sees.${key}`)}</li>)}
                                </ul>
                                <p className="text-xs text-muted-foreground">
                                    {t('connectedAppsDates', { allowed: formatDate(app.created_at, 'short'), used: formatDate(app.last_used) })}
                                </p>
                            </div>
                            <Button
                                variant="outline"
                                onClick={() => handleRemove(app)}
                                disabled={remove.isPending}
                                aria-label={`${t('connectedAppsRemove')} ${app.app.name}`}
                            >
                                {t('connectedAppsRemove')}
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
