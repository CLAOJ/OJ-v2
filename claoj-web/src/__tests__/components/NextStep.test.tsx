import { act, fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import { problemSolutionsApi, type ProblemSolutions } from '@/lib/problemSolutions';
import { problemChanged } from '@/components/admin/problem-steps/useProblemSolutions';
import { NextStep } from '@/components/admin/problem-steps/PartBar';
import type { AdminProblemDetail } from '@/types';

jest.mock('next-intl', () => ({
    useTranslations: (ns: string) => Object.assign((key: string, values?: object) => `${ns}.${key}`.replace(/^Admin\.problem\w+\./, '') + (values ? JSON.stringify(values) : ''),
        { has: (key: string) => key === 'refusals.tests_not_synced' }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: {} }));
jest.mock('@/lib/problemSolutions', () => ({ problemSolutionsApi: { list: jest.fn(), run: jest.fn() } }));
const mockError = jest.fn();
jest.mock('sonner', () => ({ toast: { error: (m: string) => mockError(m) } }));

const api = problemSolutionsApi as jest.Mocked<typeof problemSolutionsApi>;
const codes = (main: string, check = 'ok') => ({ data: [{ id: 1, is_main: true, state: main }, { id: 2, is_main: false, state: check }], languages: [] }) as unknown as ProblemSolutions;
let server: Partial<AdminProblemDetail>;
let client: QueryClient;
function Page() {
    const { data } = useQuery({ queryKey: ['admin-problem-detail', 'a'], queryFn: async () => ({ code: 'a', missing: [], ...server }) as unknown as AdminProblemDetail });
    return data ? <NextStep problem={data} part="tests" onPart={jest.fn()} /> : null;
}
const wait = (ms = 0) => act(async () => { await jest.advanceTimersByTimeAsync(ms); });
const show = async (problem: Partial<AdminProblemDetail>) => {
    server = problem;
    client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={client}><Page /></QueryClientProvider>);
    await wait();
};
const button = () => screen.queryByRole('button', { name: 'runAgain' });
beforeEach(() => { jest.resetAllMocks(); jest.useFakeTimers(); });
afterEach(() => { client.clear(); jest.useRealTimers(); });

it('offers to judge again after a change, and follows all codes to the end', async () => {
    await show({ sample: 'ok' });
    expect(screen.queryByRole('status')).toBeNull();
    expect(api.list).not.toHaveBeenCalled();

    server = { sample: 'outdated' };
    act(() => problemChanged(client, 'a'));
    await wait();
    api.run.mockResolvedValue(codes('running', 'running'));
    server = { sample: 'running' };
    fireEvent.click(button()!);
    await wait();
    expect(api.run).toHaveBeenCalledWith('a');
    expect(screen.getByText('next.sample_running')).toBeInTheDocument();

    // The sample code is done first; its state is ok while a check code still runs.
    api.list.mockResolvedValue(codes('ok', 'running'));
    server = { sample: 'ok', failed_checks: [] };
    await wait(1600);
    expect(screen.queryByRole('status')).toBeNull();
    api.list.mockResolvedValue(codes('ok', 'failed'));
    server = { sample: 'ok', failed_checks: ['greedy'] };
    await wait(1600);
    expect(screen.getByText(/next.checks.*greedy/)).toBeInTheDocument();
    const asked = api.list.mock.calls.length;
    await wait(5000);
    expect(api.list).toHaveBeenCalledTimes(asked);
});

it('says why nothing is judged', async () => {
    await show({ sample: 'outdated' });
    api.run.mockRejectedValue({ response: { data: { code: 'tests_not_synced', error: 'disk' } } });
    fireEvent.click(button()!);
    await wait();
    expect(mockError).toHaveBeenCalledWith('refusals.tests_not_synced');
});

it.each([[{ sample: 'none' }], [{ sample: 'failed' }], [{ sample: 'outdated', missing: ['tests'] }]] as Partial<AdminProblemDetail>[][])('does not offer it with %j', async problem => {
    await show(problem);
    expect(screen.getByRole('status')).toBeInTheDocument();
    expect(button()).toBeNull();
});
