import { useQuery } from '@tanstack/react-query';
import { Building2, Lightbulb, type LucideIcon } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { suggestionApi } from '@/lib/suggestions';

/** Menu entries for what the reader made here: organizations they run, suggestions they sent. */
export function useOwnLinks(open: boolean): { href: string; key: 'myOrganization' | 'mySuggestions'; Icon: LucideIcon }[] {
    const { user } = useAuth();
    // Asked when the menu first opens; most people have none.
    const { data: suggestions } = useQuery({
        queryKey: ['my-suggestions', 1],
        queryFn: () => suggestionApi.mine(1),
        enabled: open && !!user,
        staleTime: 5 * 60_000,
        retry: false,
    });
    const orgs = user?.admin_of ?? [];
    return [
        ...(orgs.length > 0 ? [{ href: orgs.length === 1 ? `/organization/${orgs[0].id}-${orgs[0].slug}` : '/organizations', key: 'myOrganization' as const, Icon: Building2 }] : []),
        ...(suggestions?.total ? [{ href: '/suggest#my-suggestions', key: 'mySuggestions' as const, Icon: Lightbulb }] : []),
    ];
}
