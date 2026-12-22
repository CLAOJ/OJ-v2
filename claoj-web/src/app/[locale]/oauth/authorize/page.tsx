'use client';

import { useCallback, useEffect, useRef } from 'react';
import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useMutation, useQuery } from '@tanstack/react-query';
import { AlertTriangle, Loader2 } from 'lucide-react';
import api, { apiErrorMessage, type ApiError } from '@/lib/api';
import { leaveTo } from '@/lib/oauth';
import { useRouter } from '@/navigation';
import { useAuth } from '@/components/providers/AuthProvider';
import BrandLogo from '@/components/common/BrandLogo';
import { Button } from '@/components/ui/Button';

type SignInRequest = {
    app: { id: string; name: string; website: string };
    return_host: string;
    scopes: string[];
    email?: string;
    full: boolean;
    needs_consent: boolean;
};

const statusOf = (err: unknown) => (err as ApiError)?.response?.status;

/** The page of "Sign in with CLAOJ" where the user lets an app use their account. */
export default function OAuthAuthorizePage() {
    const t = useTranslations('OAuthConsent');
    const { user } = useAuth();
    const router = useRouter();
    const id = useSearchParams()?.get('request') ?? '';
    // State is too late for a double click: an answer works only once.
    const answered = useRef(false);

    const { data: request, error } = useQuery({
        queryKey: ['oauth-request', id],
        queryFn: async () => (await api.get<SignInRequest>(`/oauth/requests/${encodeURIComponent(id)}`)).data,
        enabled: id !== '',
        // A finished request is gone, so asking again could only show an error.
        retry: false,
        staleTime: Infinity,
        gcTime: 0,
        refetchOnWindowFocus: false,
        refetchOnReconnect: false,
    });

    const { mutate, error: failure, isPending, isSuccess } = useMutation({
        mutationFn: async (allow: boolean) =>
            (await api.post<{ redirect_url: string }>(`/oauth/requests/${encodeURIComponent(id)}`, { allow })).data,
        onSuccess: (data) => leaveTo(data.redirect_url),
        onError: () => { answered.current = false; },
    });
    const sending = isPending || isSuccess; // the page stays up while the browser leaves
    const answer = useCallback((allow: boolean) => {
        if (answered.current) return;
        answered.current = true;
        mutate(allow);
    }, [mutate]);

    const automatic = request?.needs_consent === false;
    useEffect(() => {
        if (automatic) answer(true);
    }, [automatic, answer]);

    const problem = failure ?? error;
    const signedOut = statusOf(problem) === 401;
    useEffect(() => {
        if (signedOut) router.replace(`/login?next=${encodeURIComponent(`/oauth/authorize?request=${id}`)}`);
    }, [signedOut, router, id]);

    let content;
    if (id === '' || statusOf(problem) === 404) {
        content = <p className="text-center">{t('expired')}</p>;
    } else if (error && !signedOut) {
        content = <p role="alert" className="text-center">{apiErrorMessage(error, t('failed'))}</p>;
    } else if (!request || signedOut || (automatic && !failure)) {
        content = <Loader2 className="mx-auto h-6 w-6 animate-spin text-muted-foreground" aria-label={t('loading')} />;
    } else {
        content = (
            <>
                <div className="space-y-1 text-center">
                    <h1 className="text-xl font-semibold break-words">{t('title', { app: request.app.name })}</h1>
                    <p className="text-sm text-muted-foreground break-all">{t('returnsTo', { host: request.return_host })}</p>
                </div>
                {request.full ? (
                    <p className="flex gap-3 rounded-md border border-warning/40 bg-warning/10 p-4 text-sm">
                        <AlertTriangle className="h-5 w-5 shrink-0 text-warning" aria-hidden />
                        <span>{t('fullWarning')}</span>
                    </p>
                ) : (
                    <dl className="space-y-3 text-sm">
                        <div>
                            <dt className="font-medium">{t('willSee')}</dt>
                            <dd className="text-muted-foreground">
                                <ul>
                                    <li>{t(request.scopes.includes('profile') ? 'sees.profile' : 'sees.openid')}</li>
                                    {request.email !== undefined && (
                                        <li className="break-all">{t('seesEmail', { email: request.email })}</li>
                                    )}
                                </ul>
                            </dd>
                        </div>
                        <div>
                            <dt className="font-medium">{t('willNotGet')}</dt>
                            <dd className="text-muted-foreground">{t('notGiven')}</dd>
                        </div>
                    </dl>
                )}
                {failure && (
                    <p role="alert" className="text-sm text-destructive">{apiErrorMessage(failure, t('failed'))}</p>
                )}
                <div className="grid grid-cols-2 gap-3">
                    <Button variant="outline" onClick={() => answer(false)} disabled={sending}>{t('cancel')}</Button>
                    <Button onClick={() => answer(true)} disabled={sending}>{t('allow')}</Button>
                </div>
                {user && <p className="text-center text-xs text-muted-foreground">{t('signedInAs', { username: user.username })}</p>}
            </>
        );
    }

    return (
        <div className="mx-auto flex min-h-[60vh] w-full max-w-md flex-col justify-center py-8">
            <div className="space-y-6 rounded-md border bg-card p-6 shadow-sm">
                <div className="flex justify-center"><BrandLogo /></div>
                {content}
            </div>
        </div>
    );
}
