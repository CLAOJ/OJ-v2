'use client';

import { useState } from 'react';
import { usePathname, useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useAuth } from '@/components/providers/AuthProvider';
import { Eligible, SentNote } from '@/components/suggestions/Eligible';
import { Guide } from '@/components/suggestions/Guide';
import { SuggestForm } from '@/components/suggestions/SuggestForm';
import { CountBadge } from '@/components/ui/CountBadge';
import { useBadges } from '@/lib/badges';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

const KINDS = ['problem', 'exam'] as const;

export default function SuggestPageContent() {
    const t = useTranslations('Suggest');
    const pathname = usePathname();
    const kind = useSearchParams().get('kind') === 'exam' ? 'exam' : 'problem';
    const { user } = useAuth();
    const unseen = useBadges()?.suggestions ?? 0;
    const [sent, setSent] = useState<number | null>(null);

    return (
        <div className="mx-auto max-w-3xl space-y-5 pb-20 lg:mt-4">
            <header className="space-y-1">
                <h1 className="text-2xl font-semibold tracking-tight md:text-3xl">{t('heading')}</h1>
                <p className="text-sm text-muted-foreground">{t('intro')}</p>
                {user && (
                    <Link href="/suggest/mine" className="inline-flex min-h-11 items-center gap-2 text-sm font-medium text-primary underline-offset-4 hover:underline sm:min-h-0">
                        {t('mine')}<CountBadge count={unseen} label={t('unseenCount', { count: unseen })} />
                    </Link>
                )}
            </header>
            <nav aria-label={t('switch')} className="grid grid-cols-2 gap-1 rounded-md bg-muted p-1">
                {KINDS.map(k => (
                    <button key={k} type="button" aria-current={k === kind ? 'page' : undefined}
                        // Not a route change: the text and files of both forms stay.
                        onClick={() => window.history.replaceState(null, '', `${pathname}?kind=${k}`)}
                        className={cn('min-h-11 rounded px-3 text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:min-h-9',
                            k === kind ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground')}>
                        {t(`kinds.${k}`)}
                    </button>
                ))}
            </nav>
            {sent !== null && <SentNote id={sent} onClose={() => setSent(null)} />}
            <Guide />
            <Eligible kind={kind} next={`/suggest?kind=${kind}`}>
                {(eligibility, username) => KINDS.map(k => (
                    <div key={k} hidden={k !== kind}>
                        <SuggestForm kind={k} user={username} eligibility={eligibility} onSent={id => {
                            setSent(id);
                            window.scrollTo({ top: 0 });
                        }} />
                    </div>
                ))}
            </Eligible>
        </div>
    );
}
