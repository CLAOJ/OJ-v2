import { AlertCircle, CheckCircle2, XCircle } from 'lucide-react';
import { Badge } from '@/components/ui/Badge';
import { cn } from '@/lib/utils';
import { ticketStatus, type TicketStatus } from '@/lib/ticketStatus';

/**
 * The status a ticket shows in the UI, derived from the two booleans the API
 * stores. Every ticket screen uses these two components so the icon and the
 * badge cannot drift apart.
 *
 * Translations arrive as `labels` from the caller: the public pages ship the
 * `Ticket` namespace and the admin pages ship `Admin.Tickets`, so this shared
 * component must not call `useTranslations` on a section-only namespace
 * (see `src/__tests__/lib/i18nScope.test.ts`).
 */
interface TicketStatusFields {
    is_open: boolean;
    /** Optional in the public list payloads, where it may be absent. */
    is_contributive?: boolean | null;
}

export interface TicketStatusLabels {
    open: string;
    closed: string;
    resolved: string;
}

const ICONS: Record<TicketStatus, { Icon: typeof AlertCircle; tone: string }> = {
    open: { Icon: AlertCircle, tone: 'text-warning' },
    resolved: { Icon: CheckCircle2, tone: 'text-success' },
    closed: { Icon: XCircle, tone: 'text-muted-foreground' },
};

export function TicketStatusIcon({
    is_open,
    is_contributive,
    size = 20,
    className,
}: TicketStatusFields & { size?: number; className?: string }) {
    const { Icon, tone } = ICONS[ticketStatus({ is_open, is_contributive })];
    return <Icon size={size} className={cn(tone, 'flex-shrink-0', className)} />;
}

/**
 * `palette` only picks the accent colour: public screens tint the open badge
 * amber, admin screens tint it warning.
 */
export function TicketStatusBadge({
    is_open,
    is_contributive,
    labels,
    palette = 'public',
    className,
}: TicketStatusFields & { labels: TicketStatusLabels; palette?: 'public' | 'admin'; className?: string }) {
    const status = ticketStatus({ is_open, is_contributive });

    if (status === 'resolved') {
        return (
            <Badge className={cn('text-xs font-medium bg-success/10 text-success border-success/20', className)}>
                <CheckCircle2 size={12} className="inline mr-1" /> {labels.resolved}
            </Badge>
        );
    }

    if (status === 'open') {
        return (
            <Badge
                className={cn(
                    'text-xs font-medium bg-warning/10',
                    palette === 'admin' ? 'text-warning' : 'text-amber-500',
                    'border-warning/20',
                    className,
                )}
            >
                {labels.open}
            </Badge>
        );
    }

    return (
        <Badge variant="secondary" className={cn('text-xs font-medium', className)}>
            {labels.closed}
        </Badge>
    );
}