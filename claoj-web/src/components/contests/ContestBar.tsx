'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { BarChart3, ListOrdered, Trophy } from 'lucide-react';
import api from '@/lib/api';
import { Link } from '@/navigation';
import type { ContestDetail } from '@/types';

/** Way back to the contest from its problem and submission pages. */
export function ContestBar({ contestKey }: { contestKey: string }) {
    const t = useTranslations('Contest');
    const { data: contest, isError } = useQuery({
        queryKey: ['contest', contestKey],
        queryFn: async () => (await api.get<ContestDetail>(`/contest/${contestKey}`)).data,
    });
    if (isError) return null;
    const base = `/contest/${contestKey}`;
    const link = 'inline-flex min-h-10 sm:min-h-8 items-center gap-1.5 font-medium text-muted-foreground hover:text-primary transition-colors';

    return (
        <nav aria-label={t('title')} className="mb-4 flex flex-wrap items-center gap-x-5 rounded-md border bg-card px-4 py-1 text-sm shadow-sm">
            <Link href={base} className="inline-flex min-h-10 sm:min-h-8 min-w-0 max-sm:w-full items-center gap-2 font-semibold hover:text-primary transition-colors">
                <Trophy size={16} className="shrink-0 text-primary" />
                <span className="truncate">{contest?.name ?? contestKey}</span>
            </Link>
            <Link href={`${base}?tab=problems`} className={link}><ListOrdered size={16} />{t('problems')}</Link>
            <Link href={`${base}?tab=scoreboard`} className={link}><BarChart3 size={16} />{t('scoreboard')}</Link>
        </nav>
    );
}
