'use client';

import { useId, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { Building2, Lightbulb, ScrollText } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { cn } from '@/lib/utils';
import { suggestionApi, type SuggestionKind } from '@/lib/suggestions';
import { Link } from '@/navigation';

const ICONS = { problem: Lightbulb, exam: ScrollText, organization: Building2 };
export const SUGGEST_HREF = { problem: '/suggest?kind=problem', exam: '/suggest?kind=exam', organization: '/suggest/organization' };
const RULES = { min_rating: 1400, organization_rating: 1600 };

/**
 * The way to suggest something, for everyone. Who may not is told why on hover,
 * focus and tap: the button stays focusable, only its look is that of a disabled one.
 */
export function SuggestEntry({ kind, className, popover = false }: {
    kind: SuggestionKind;
    className?: string;
    /** Shows the explanation over the page instead of below the button. */
    popover?: boolean;
}) {
    const t = useTranslations('SuggestEntry');
    const { user, loading } = useAuth();
    const [open, setOpen] = useState(false);
    const id = useId();
    const { data, isError } = useQuery({
        queryKey: ['suggestion-eligibility'],
        queryFn: suggestionApi.eligibility,
        enabled: !!user,
        staleTime: 300_000,
    });
    const Icon = ICONS[kind];
    const rules = data?.rules ?? RULES;
    const mine = data?.[kind];
    const needsProof = !!mine?.ok && !!mine.needs_proof;
    // The limits on sending are explained on the page itself, beside what was typed.
    const closed = !user || (!!mine && !mine.ok && ['sign_in', 'not_eligible', 'restricted', 'admin_limit'].includes(mine.reason));
    const label = <><Icon size={16} aria-hidden className="shrink-0" />{t(kind)}</>;
    const look = 'inline-flex min-h-11 w-full items-center justify-center gap-2 rounded-md border border-dashed px-3 text-sm font-medium transition-colors sm:min-h-9' + (popover ? ' max-sm:w-auto' : '');
    // On a phone the button has a row of its own, so that the explanation starts at the edge.
    const row = popover && 'max-sm:basis-full';

    if (user && (isError || (mine && !closed && !needsProof))) {
        return <div className={cn(row, className)}><Link href={SUGGEST_HREF[kind]} className={cn(look, 'bg-card hover:bg-muted')}>{label}</Link></div>;
    }

    const rating = kind === 'organization' ? rules.organization_rating : rules.min_rating;
    return (
        <div
            className={cn('relative', row, className)}
            onMouseEnter={() => setOpen(true)}
            onMouseLeave={() => setOpen(false)}
            onFocus={() => setOpen(true)}
            onBlur={e => { if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false); }}
            onKeyDown={e => { if (e.key === 'Escape') setOpen(false); }}
        >
            <button type="button" aria-disabled="true" aria-describedby={id} onClick={() => setOpen(true)}
                className={cn(look, 'cursor-help border-border text-muted-foreground opacity-70')}>
                {label}
            </button>
            <div id={id} role="note" className={cn(
                'rounded-md border bg-popover p-3 text-sm text-popover-foreground',
                open ? 'block' : 'hidden',
                popover ? 'absolute left-0 top-full sm:left-auto sm:right-0 z-30 w-72 max-w-[calc(100vw-2rem)] shadow-md' : 'mt-2',
            )}>
                {loading || (user && !mine) ? <p>{t('checking')}</p> : (
                    <>
                        <p>{mine?.reason === 'restricted' || mine?.reason === 'admin_limit' ? t(mine.reason) : t(`needs.${kind}`, { rating })}</p>
                        {user && data && !['restricted', 'admin_limit'].includes(mine?.reason ?? '') && (
                            <p className="mt-1 text-muted-foreground">
                                {data.rating == null ? t('unrated')
                                    : data.rating < rating ? t('youHave', { rating: data.rating, missing: rating - data.rating })
                                        : t('noContest')}
                            </p>
                        )}
                        {!user && <Link href={`/login?next=${encodeURIComponent(SUGGEST_HREF[kind])}`} className="mt-2 inline-flex min-h-10 items-center font-medium text-primary underline underline-offset-4 sm:min-h-0">{t('signIn')}</Link>}
                        {needsProof && <Link href={SUGGEST_HREF.organization} className="mt-2 inline-flex min-h-10 items-center font-medium text-primary underline underline-offset-4 sm:min-h-0">{t('withProof')}</Link>}
                    </>
                )}
            </div>
        </div>
    );
}
