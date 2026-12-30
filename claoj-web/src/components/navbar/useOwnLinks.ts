import { Building2, Lightbulb, type LucideIcon } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { useBadges, waitingIn } from '@/lib/badges';

export interface OwnLink {
    href: string;
    key: 'myOrganizations' | 'mySuggestions';
    Icon: LucideIcon;
    /** What waits behind it. */
    count: number;
}

/** Menu entries for what the reader is in and what they sent, and how much waits altogether. */
export function useOwnLinks(enabled: boolean): { links: OwnLink[]; total: number } {
    const { user } = useAuth();
    const badges = useBadges(enabled);
    if (!enabled || !user) return { links: [], total: 0 };
    const organizations = badges ? badges.organizations.reduce((n, o) => n + waitingIn(o), badges.invitations + badges.organization_requests) : 0;
    return {
        total: badges?.total ?? 0,
        links: [
            { href: '/organizations#mine', key: 'myOrganizations', Icon: Building2, count: organizations },
            { href: '/suggest/mine', key: 'mySuggestions', Icon: Lightbulb, count: badges?.suggestions ?? 0 },
        ],
    };
}
