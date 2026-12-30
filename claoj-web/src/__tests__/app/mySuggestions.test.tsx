import { render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import '@/lib/date';
import api from '@/lib/api';
import { MySuggestions } from '@/components/suggestions/MySuggestions';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), defaults: {} } }));
jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key, useLocale: () => 'vi' }));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...props }: { href: string; children: React.ReactNode; prefetch?: boolean }) => <a href={href} {...props}>{children}</a>,
}));
let mockUser: object | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));

const get = api.get as jest.Mock;
const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><MySuggestions /></QueryClientProvider>,
);
const row = { id: 7, kind: 'problem', state: 'changes', title: 'Tổng hai số', sent_at: '2026-12-20T10:00:00Z', decided_at: '2026-12-21T10:00:00Z', unseen: true };

beforeEach(() => { jest.clearAllMocks(); mockUser = { username: 'an' }; });

it('lists what the reader suggested, and nothing to fill in', async () => {
    get.mockResolvedValue({ data: { data: [row, { ...row, id: 6, kind: 'exam', state: 'waiting', title: 'Đề HSG', decided_at: null, unseen: undefined }], total: 2 } });
    show();
    const [first, second] = await screen.findAllByRole('listitem');
    expect(get).toHaveBeenCalledWith(expect.stringContaining('/suggestions?organizations=false&page=1'));
    expect(within(first).getByRole('link', { name: 'Tổng hai số' })).toHaveAttribute('href', '/suggest/7');
    for (const text of ['unseen', 'changes', 'item.answered', 'kinds.problem']) expect(first).toHaveTextContent(text);
    expect(second).toHaveTextContent('waiting');
    expect(second).not.toHaveTextContent('unseen');
    expect(second).not.toHaveTextContent('item.answered');
    expect(screen.getByRole('link', { name: 'suggestNew' })).toHaveAttribute('href', '/suggest');
    expect(document.querySelector('form, input, textarea')).toBeNull();
});

it('does not call a withdrawal an answer', async () => {
    get.mockResolvedValue({ data: { data: [{ ...row, state: 'withdrawn', unseen: undefined }], total: 1 } });
    show();
    expect(await screen.findByRole('listitem')).not.toHaveTextContent('item.answered');
});

it('explains an empty list, with one way to begin', async () => {
    get.mockResolvedValue({ data: { data: [], total: 0 } });
    show();
    expect(await screen.findByText('mineEmpty')).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'suggestNew' })).toHaveLength(1);
});

it('asks to sign in and comes back', () => {
    mockUser = null;
    show();
    expect(screen.getByRole('link', { name: 'signIn' })).toHaveAttribute('href', '/login?next=%2Fsuggest%2Fmine');
    expect(get).not.toHaveBeenCalled();
});

it('offers to try again when loading fails', async () => {
    get.mockRejectedValue(new Error('x'));
    show();
    expect(await screen.findByText('loadFailed')).toBeInTheDocument();
});
