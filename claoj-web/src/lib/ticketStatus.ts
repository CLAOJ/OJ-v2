/**
 * The three ticket states shown in the UI. The API only stores two booleans
 * (`is_open`, `is_contributive`), so the visible status is derived here:
 * a closed ticket that was marked contributive counts as resolved.
 */
export type TicketStatus = 'open' | 'closed' | 'resolved';

/**
 * Derive the display status of a ticket:
 * closed + contributive → resolved; any open ticket → open; otherwise closed.
 * `is_contributive` is optional so partial list payloads work too.
 */
export function ticketStatus(t: { is_open: boolean; is_contributive?: boolean | null }): TicketStatus {
    if (t.is_open) return 'open';
    return t.is_contributive ? 'resolved' : 'closed';
}