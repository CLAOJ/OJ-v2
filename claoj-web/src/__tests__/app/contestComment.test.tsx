import { Suspense, act, createElement } from 'react';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ContestPageContent from '@/app/[locale]/contest/[key]/ContestPageContent';
import api from '@/lib/api';

jest.mock('next-intl', () => {
    const t = Object.assign((key: string) => key, { has: () => false, rich: (key: string) => key });
    return { useTranslations: () => t, useLocale: () => 'en' };
});
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams('tab=clarifications'), useParams: () => ({}) }));
jest.mock('@/navigation', () => ({
    Link: ({ href, children }: { href: string; children?: React.ReactNode }) => createElement('a', { href }, children),
    useRouter: () => ({ replace: jest.fn(), push: jest.fn() }), usePathname: () => '/contest/r1',
}));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: null, refresh: jest.fn() }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/contexts/WebSocketContext', () => ({ useWebSocketContext: () => ({ status: 'closed' }), useEventChannel: () => undefined }));
jest.mock('@/hooks/useRequireAuth', () => ({ useRequireAuth: () => ({ requireAuth: jest.fn() }) }));
jest.mock('@/components/common/Comments', () => ({ __esModule: true, default: () => createElement('p', null, 'the comments') }));
jest.mock('@/components/ui/MathRenderer', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/contests/ClarificationList', () => ({ ContestClarificationList: () => createElement('p', null, 'the clarifications') }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn() } }));

it('opens the tab with the comments for a link to one, on another tab of the contest', async () => {
    const contest = { key: 'r1', name: 'Round', start_time: '2020-01-01T00:00:00Z', end_time: '2020-01-01T02:00:00Z', problems: [], authors: [], organizations: [], tags: [] };
    (api.get as jest.Mock).mockResolvedValue({ data: contest });
    window.history.replaceState(null, '', '/contest/r1?tab=clarifications');
    await act(async () => {
        render(createElement(QueryClientProvider, { client: new QueryClient({ defaultOptions: { queries: { retry: false } } }) },
            createElement(Suspense, null, createElement(ContestPageContent, { params: Promise.resolve({ key: 'r1' }), initial: contest as never }))));
    });
    expect(screen.getByText('the clarifications')).toBeInTheDocument();
    expect(screen.queryByText('the comments')).toBeNull();
    await act(async () => {
        window.history.replaceState(null, '', '/contest/r1?tab=clarifications#comment-7');
        window.dispatchEvent(new Event('hashchange'));
    });
    expect(await screen.findByText('the comments')).toBeInTheDocument();
    expect(window.location.search + window.location.hash).toBe('#comment-7');
});
