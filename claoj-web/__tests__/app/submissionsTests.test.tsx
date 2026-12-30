import { createElement } from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import SubmissionListPage from '@/app/[locale]/submissions/page';
import api from '@/lib/api';

jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { rich: (key: string) => key }), useLocale: () => 'en' }));
jest.mock('@/navigation', () => ({ useRouter: () => ({}), Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams(mockQuery) }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() }, apiErrorMessage: jest.fn() }));
jest.mock('@/contexts/WebSocketContext', () => ({ useEventChannel: jest.fn() }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/components/submissions/ResultChart', () => ({ __esModule: true, default: () => null }));

let mockQuery = '';
let mockUser: { username: string } | null = null;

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

describe('the submissions of a contest', () => {
    const contest = { key: 'live', name: 'Round', virtual: false, spectating: false, strict: true, problems: ['p'], started_at: '2026-01-01T00:00:00Z', ends_at: '2026-01-01T05:00:00Z' };
    const open = (strict: boolean) => {
        (api.get as jest.Mock).mockReset().mockImplementation(async (url: string) => ({
            data: url === '/me/contest' ? { now: contest.started_at, contest: { ...contest, strict } }
                : url === '/me/exam-attempt' ? { now: contest.started_at, attempt: null } : { data: [], total: 0 },
        }));
        mockUser = { username: 'alice' };
        render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><SubmissionListPage /></QueryClientProvider>);
    };
    const asked = () => (api.get as jest.Mock).mock.calls.filter(([url]) => url === '/submissions').map(([, o]) => o.params);
    afterEach(() => { mockQuery = ''; mockUser = null; });

    it('have the bar of the contest', async () => {
        mockQuery = 'contest=live';
        open(false);
        expect(await screen.findByRole('link', { name: 'Round' })).toHaveAttribute('href', '/contest/live');
        expect(screen.getByLabelText('usernameLabel')).toBeEnabled();
    });

    it('show only their own while the contest is strict', async () => {
        mockQuery = 'contest=live&user=alice';
        open(true);
        await waitFor(() => expect(screen.getByLabelText('usernameLabel')).toBeDisabled());
        fireEvent.click(screen.getByRole('button', { name: 'reset' }));
        await new Promise(done => setTimeout(done, 400)); // longer than the typing pause
        expect(asked().length).toBeGreaterThan(0);
        expect(asked().every(params => params.get('user') === 'alice')).toBe(true);
    });
});
