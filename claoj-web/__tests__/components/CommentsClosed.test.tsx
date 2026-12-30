import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import Comments from '@/components/common/Comments';
import api from '@/lib/api';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { username: 'me' } }) }));
jest.mock('@/hooks/useRequireAuth', () => ({ useRequireAuth: () => ({ requireAuth: jest.fn() }) }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: ({ content }: { content: string }) => <p>{content}</p> }));
jest.mock('@/components/common/MarkdownEditor', () => ({ MarkdownEditor: () => <textarea aria-label="write" /> }));

const show = (closed?: string) => {
    (api.get as jest.Mock).mockResolvedValue({ data: { data: [{ id: 1, author: 'me', body: 'An old comment', score: 0, time: '2026-01-01T00:00:00Z' }] } });
    render(<QueryClientProvider client={new QueryClient()}><Comments page="c:k" closed={closed} /></QueryClientProvider>);
};

it('keeps comments readable while they are closed, and says why', async () => {
    show('Closed during the contest');
    expect(await screen.findByText('An old comment')).toBeInTheDocument();
    expect(screen.getByText('Closed during the contest')).toBeInTheDocument();
    expect(screen.queryByLabelText('write')).toBeNull();
    expect(screen.queryByRole('button', { name: 'reply' })).toBeNull();
});

it('takes comments otherwise', async () => {
    show();
    expect(await screen.findByLabelText('write')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'reply' })).toBeInTheDocument();
});
