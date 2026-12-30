'use client';

import { useTranslations } from 'next-intl';
import { Badge } from '@/components/ui/Badge';
import { formatDate } from '@/lib/date';
import type { SuggestionRow } from '@/lib/suggestions';
import { Link } from '@/navigation';
import { StateBadge } from './StateBadge';

// Withdrawing sets decided_at too, and it stays when the suggestion is sent again.
const ANSWERED = ['changes', 'accepted', 'declined'];

/** One of the reader's own suggestions or requests in a list. Needs Suggest.item, .states and .unseen. */
export function SuggestionItem({ row, kind }: { row: SuggestionRow; /** What it is, in words. */ kind: string }) {
    const t = useTranslations('Suggest');
    return (
        <li className="relative flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3 transition-colors hover:bg-muted/40">
            <div className="min-w-0 flex-1 basis-48">
                <Link href={`/suggest/${row.id}`} prefetch={false} className="font-medium [overflow-wrap:anywhere] after:absolute after:inset-0 after:content-['']">{row.title}</Link>
                <p className="text-xs text-muted-foreground">
                    {kind} · {t('item.sent', { date: formatDate(row.sent_at) })}
                    {row.decided_at && ANSWERED.includes(row.state) && ` · ${t('item.answered', { date: formatDate(row.decided_at) })}`}
                </p>
            </div>
            <div className="flex shrink-0 items-center gap-2">
                {row.unseen && <Badge variant="destructive">{t('unseen')}</Badge>}
                <StateBadge row={row} />
            </div>
        </li>
    );
}
