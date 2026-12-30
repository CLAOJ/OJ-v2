import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useOwnLinks } from '@/components/navbar/useOwnLinks';
import api from '@/lib/api';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
let mockUser: { username: string } | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser }) }));

const get = api.get as jest.Mock;
const own = (enabled = true) => {
    const client = new QueryClient();
    return renderHook(() => useOwnLinks(enabled), {
        wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>,
    }).result;
};
beforeEach(() => {
    get.mockReset().mockRejectedValue(new Error('offline'));
    mockUser = { username: 'an' };
});

it('asks nothing for a guest or during an exam', () => {
    expect(own(false).current).toEqual({ links: [], total: 0 });
    mockUser = null;
    expect(own().current).toEqual({ links: [], total: 0 });
    expect(get).not.toHaveBeenCalled();
});

it('always has both entries, also when nothing is known', async () => {
    const result = own();
    await waitFor(() => expect(get).toHaveBeenCalledWith('/me/badges'));
    expect(result.current.links.map(l => [l.key, l.count])).toEqual([['myOrganizations', 0], ['mySuggestions', 0]]);
});

it('counts what waits behind each entry, and all of it together', async () => {
    get.mockResolvedValue({ data: {
        total: 12, suggestions: 1, invitations: 2, organization_requests: 1, contests: [{ key: 'c', name: 'C', questions: 2 }],
        organizations: [{ id: 4, slug: 'lop', requests: 3, questions: 1, decisions: 1 }, { id: 5, slug: 'truong', requests: 1, questions: 0, decisions: 0 }],
    } });
    const result = own();
    await waitFor(() => expect(result.current.total).toBe(12));
    expect(result.current.links.map(l => l.count)).toEqual([9, 1]);
});
