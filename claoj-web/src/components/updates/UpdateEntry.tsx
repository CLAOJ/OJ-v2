'use client';

import { useLocale } from 'next-intl';
import Markdown from '@/components/common/Markdown';
import { formatShortDate } from '@/lib/date';
import { updateIn, type SiteUpdate } from '@/lib/updates';
import { Link } from '@/navigation';

/** One entry. In the list its title leads to the page of the entry. */
export function UpdateEntry({ update, linked = false }: { update: SiteUpdate; linked?: boolean }) {
    const { title, text } = updateIn(update, useLocale());
    const Heading = linked ? 'h2' : 'h1';
    return (
        <article className="space-y-3 rounded-md border bg-card p-4 md:p-6">
            {update.published_at && <time dateTime={update.published_at} className="text-sm text-muted-foreground">{formatShortDate(update.published_at)}</time>}
            <Heading className={linked ? 'text-xl font-semibold [overflow-wrap:anywhere]' : 'text-2xl font-semibold tracking-tight [overflow-wrap:anywhere] md:text-3xl'}>
                {linked ? <Link href={`/updates/${update.id}`} className="hover:text-primary hover:underline underline-offset-4">{title}</Link> : title}
            </Heading>
            <Markdown content={text} className="break-words" />
        </article>
    );
}
