'use client';

import { useTranslations } from 'next-intl';
import { formatDate } from '@/lib/date';
import type { SuggestionDetail } from '@/lib/suggestions';

/** Everything that happened to a suggestion, with who did it. */
export function History({ events }: { events: SuggestionDetail['events'] }) {
    const t = useTranslations('Suggest');
    return (
        <section aria-labelledby="suggestion-history" className="space-y-2">
            <h2 id="suggestion-history" className="text-sm font-semibold">{t('history')}</h2>
            <ol className="space-y-2 border-l pl-4 text-sm">
                {events.map((e, i) => (
                    <li key={i}>
                        <p>{t.has(`events.${e.action}`) ? t(`events.${e.action}`, { user: e.actor }) : e.actor} <span className="text-muted-foreground" title={formatDate(e.created_at, 'long')}>· {formatDate(e.created_at)}</span></p>
                        {e.comment && <p className="whitespace-pre-wrap text-muted-foreground [overflow-wrap:anywhere]">{e.comment}</p>}
                    </li>
                ))}
            </ol>
        </section>
    );
}
