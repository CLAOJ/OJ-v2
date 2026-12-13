import { ticketStatus } from '@/lib/ticketStatus';

describe('ticketStatus', () => {
    it('reports open while the ticket is open, contributive or not', () => {
        expect(ticketStatus({ is_open: true, is_contributive: false })).toBe('open');
        expect(ticketStatus({ is_open: true, is_contributive: true })).toBe('open');
    });

    it('reports closed when closed and not contributive', () => {
        expect(ticketStatus({ is_open: false, is_contributive: false })).toBe('closed');
    });

    it('reports resolved when closed and contributive', () => {
        expect(ticketStatus({ is_open: false, is_contributive: true })).toBe('resolved');
    });

    it('treats a missing is_contributive flag as not contributive', () => {
        expect(ticketStatus({ is_open: false })).toBe('closed');
    });
});