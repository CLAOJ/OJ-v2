'use client';

import { useTranslations } from 'next-intl';
import { Badge } from '@/components/ui/Badge';
import type { SuggestionRow } from '@/lib/suggestions';

const VARIANTS = { waiting: 'outline', changes: 'warning', accepted: 'success', declined: 'secondary', withdrawn: 'secondary' } as const;

export function StateBadge({ row }: { row: Pick<SuggestionRow, 'state' | 'spam'> }) {
    const t = useTranslations('Suggest.states');
    return <Badge variant={row.spam ? 'destructive' : VARIANTS[row.state]} className="shrink-0 whitespace-nowrap">{t(row.spam ? 'spam' : row.state)}</Badge>;
}
