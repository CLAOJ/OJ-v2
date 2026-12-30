'use client';

import { useTranslations } from 'next-intl';
import { Crown, Shield } from 'lucide-react';
import { Badge } from '@/components/ui/Badge';

/** Marks an administrator or deputy; nothing for others. */
export function RoleBadge({ role }: { role: string }) {
    const t = useTranslations('Organization');
    if (role !== 'admin' && role !== 'deputy') return null;
    const Icon = role === 'admin' ? Crown : Shield;
    return (
        <Badge variant={role === 'admin' ? 'warning' : 'secondary'} className="shrink-0 whitespace-nowrap">
            <Icon size={12} className="mr-1 inline" aria-hidden />{t(role)}
        </Badge>
    );
}
