import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useOwnLinks } from '@/components/navbar/useOwnLinks';
import { suggestionApi } from '@/lib/suggestions';

jest.mock('@/lib/suggestions', () => ({ suggestionApi: { mine: jest.fn() } }));
let mockUser: { username: string; admin_of?: { id: number; name: string; slug: string }[] } | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser }) }));

const mine = suggestionApi.mine as jest.Mock;
const orgs = [{ id: 4, name: 'Lớp', slug: 'lop' }, { id: 5, name: 'Trường', slug: 'truong' }];
const links = (open = true) => {
    const client = new QueryClient();
    return renderHook(() => useOwnLinks(open).map(l => l.href), {
        wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider>,
    }).result;
};
beforeEach(() => {
    mine.mockReset().mockResolvedValue({ total: 0 });
    mockUser = { username: 'an' };
});

it('asks nothing for a guest or before the menu opens', () => {
    links(false);
    mockUser = null;
    expect(links().current).toEqual([]);
    expect(mine).not.toHaveBeenCalled();
});

it('has no links for who has neither', async () => {
    const result = links();
    await waitFor(() => expect(mine).toHaveBeenCalled());
    expect(result.current).toEqual([]);
});

it('leads to suggestions once there are some', async () => {
    mine.mockResolvedValue({ total: 2 });
    const result = links();
    await waitFor(() => expect(result.current).toEqual(['/suggest#my-suggestions']));
});

it('leads to the one organization, or to the list of several', () => {
    mockUser = { username: 'an', admin_of: orgs.slice(0, 1) };
    expect(links().current).toEqual(['/organization/4-lop']);
    mockUser = { username: 'an', admin_of: orgs };
    expect(links().current).toEqual(['/organizations']);
});
