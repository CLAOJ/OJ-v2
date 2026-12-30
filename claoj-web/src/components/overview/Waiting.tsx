'use client';

import { useTranslations } from 'next-intl';
import { ChevronRight } from 'lucide-react';
import { formatDate } from '@/lib/date';
import type { OverviewGroup } from '@/lib/overview';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

/** What needs a decision, one card for each kind that has something. */
export function Waiting({ groups, className }: { groups: OverviewGroup[]; className?: string }) {
    const t = useTranslations('Overview');
    const waiting = groups.filter(g => g.count > 0);
    if (!waiting.length) return <p className="rounded-md border bg-card px-4 py-3 text-sm text-muted-foreground">{t('nothing')}</p>;
    return (
        <ul className={cn('grid items-start gap-3 md:grid-cols-2 xl:grid-cols-3', className)}>
            {waiting.map(g => (
                <li key={g.kind} className="overflow-hidden rounded-md border bg-card">
                    <div className="flex min-h-11 items-center gap-2 border-b bg-secondary/60 px-4 py-2">
                        <h3 className="flex-1 text-sm font-semibold">
                            {t(`kinds.${g.kind}`)} <span className="ml-1 tabular-nums text-primary">{g.count}</span>
                        </h3>
                        {g.link && (
                            <Link href={g.link} aria-label={t('allOf', { kind: t(`kinds.${g.kind}`) })} className="inline-flex min-h-10 items-center text-xs text-primary hover:underline sm:min-h-0">
                                {t('all')}<ChevronRight size={14} aria-hidden />
                            </Link>
                        )}
                    </div>
                    <ul className="divide-y text-sm">
                        {g.items.map((item, i) => (
                            <li key={i}>
                                <Link href={item.link} prefetch={false} className="block px-4 py-2 hover:bg-muted/40">
                                    <span className="block truncate font-medium">{item.title}</span>
                                    <span className="text-xs text-muted-foreground">{item.sender && `${item.sender} · `}<span title={formatDate(item.since, 'long')}>{formatDate(item.since)}</span></span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </li>
            ))}
        </ul>
    );
}
