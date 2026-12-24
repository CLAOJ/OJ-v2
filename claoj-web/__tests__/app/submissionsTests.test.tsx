import { createElement } from 'react';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import SubmissionListPage from '@/app/[locale]/submissions/page';
import api from '@/lib/api';

jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { rich: (key: string) => key }), useLocale: () => 'en' }));
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams('') }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() }, apiErrorMessage: jest.fn() }));
jest.mock('@/contexts/WebSocketContext', () => ({ useEventChannel: jest.fn() }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: null }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/components/submissions/ResultChart', () => ({ __esModule: true, default: () => null }));

const row = {
    user: 'alice', problem: 'p', language: 'CPP17', status: 'D', result: 'WA', time: 1, memory: 1024,
    date: '2026-12-24T00:00:00Z', points: 1.5, case_points: 801, case_total: 1873,
};

it('shows tests passed, not points', async () => {
    (api.get as jest.Mock).mockImplementation(async (url: string) => ({
        data: url === '/submissions'
            ? { data: [
                { ...row, id: 1, problem_name: 'Partial', tests_passed: 58, tests_total: 90 },
                { ...row, id: 2, problem_name: 'Zero', tests_passed: 0, tests_total: 90 },
                { ...row, id: 3, problem_name: 'Queued', status: 'QU', result: null, points: null, case_points: 0, case_total: 0, tests_passed: 0, tests_total: 0 },
            ], total: 3 }
            : { data: [] },
    }));
    render(
        <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
            <SubmissionListPage />
        </QueryClientProvider>
    );

    const text = (await screen.findByText('Partial')).closest('tr')!.textContent!;
    expect(text.match(/58\/90/g)).toHaveLength(2); // desktop cell and phone line
    expect(text).not.toContain('1873');
    expect(screen.getByText('Zero').closest('tr')!.textContent).toContain('0/90');
    expect(screen.getByText('Queued').closest('tr')!.textContent).not.toContain('0/0');
});
