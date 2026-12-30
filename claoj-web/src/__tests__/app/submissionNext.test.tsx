import { act, render, screen } from '@testing-library/react';
import { Suspense } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import SubmissionPageContent, { type SubmissionDetail } from '@/app/[locale]/submission/[id]/SubmissionPageContent';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(() => new Promise(() => {})), post: jest.fn() } }));
jest.mock('next/navigation', () => ({ useRouter: () => ({ push: jest.fn() }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
let mockReader = 'an';
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { username: mockReader }, loading: false }) }));
jest.mock('@/contexts/WebSocketContext', () => ({ useWebSocketContext: () => ({ status: 'connected' }), useEventChannel: jest.fn() }));
jest.mock('@/components/exams/AttemptBar', () => ({ AttemptBar: () => null }));
jest.mock('@/components/contests/ContestBar', () => ({ ContestBar: () => null }));
jest.mock('@/components/submission/SubmissionSource', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/submission/TestCaseResults', () => ({ __esModule: true, default: () => null }));
let mockLock: object | null = null;
jest.mock('@/lib/examLock', () => ({ useLock: () => mockLock, useLeaveFor: jest.fn() }));
let mockAttempt: object | null | undefined = null;
jest.mock('@/lib/examAttempts', () => ({ useRunningAttempt: () => mockAttempt }));

const sub = {
    id: 7, problem: 'a', problem_name: 'A', user: 'an', date: '2026-12-29T10:00:00Z', language: 'CPP17', status: 'D', result: 'AC',
    points: 1, time: 0.1, memory: 1024, case_total: 0, test_cases: [], source: '',
} as unknown as SubmissionDetail;
const show = async (over: object = {}) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const params = Promise.resolve({ id: '7' });
    await act(async () => {
        render(<QueryClientProvider client={client}><Suspense><SubmissionPageContent params={params} initial={{ ...sub, ...over }} /></Suspense></QueryClientProvider>);
    });
};
const nextLink = () => document.querySelector('a[href="/problem/c"]');
const listLink = () => document.querySelector('a[href="/problems?group=2"]');
const resubmit = (name: string) => screen.queryByRole('link', { name });

beforeEach(() => {
    mockReader = 'an';
    mockLock = null;
    mockAttempt = null;
    sessionStorage.setItem('problemTrail', JSON.stringify({ href: '/problems?group=2', items: [
        { code: 'a', name: 'A', solved: false }, { code: 'b', name: 'B', solved: true }, { code: 'c', name: 'C', solved: false },
    ] }));
});

it('leads from a solved problem to the next unsolved one and back to the list', async () => {
    await show();
    expect(nextLink()).toBeInTheDocument();
    expect(screen.queryByText('listDone')).toBeNull();
    expect(listLink()).toBeInTheDocument();
    expect(resubmit('resubmit')).toBeInTheDocument();
});

it('says so when all that follow are solved, and leads back to the list', async () => {
    sessionStorage.setItem('problemTrail', JSON.stringify({ href: '/problems?group=2', items: [{ code: 'a', name: 'A', solved: false }, { code: 'b', name: 'B', solved: true }] }));
    await show();
    expect(screen.getByText('listDone')).toBeInTheDocument();
    expect(listLink()).toHaveClass('bg-primary');
});

it('asks to fix a wrong solution, and leads nowhere else', async () => {
    await show({ result: 'WA' });
    expect(resubmit('fixAndResubmit')).toBeInTheDocument();
    expect(nextLink()).toBeNull();
    expect(listLink()).toBeNull();
});

it.each<[string, object, () => void]>([
    ['in a contest', { contest_key: 'round1' }, () => {}],
    ['while the result is held', { held: true }, () => {}],
    ['in exam mode', {}, () => { mockLock = { kind: 'exam', home: '/exams/x', mine: '/exam-attempts/1', problems: ['a'], startedAt: '2026-12-29T09:00:00Z' }; }],
    ['in a mock exam for practice', {}, () => { mockAttempt = { id: 1, mode: 'practice', problems: [{ code: 'a' }] }; }],
    ['until it is known whether a mock exam runs', {}, () => { mockAttempt = undefined; }],
    ['on the solution of someone else', {}, () => { mockReader = 'binh'; }],
])('does not lead away %s', async (_, over, set) => {
    set();
    await show(over);
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('A');
    expect(nextLink()).toBeNull();
    expect(listLink()).toBeNull();
});
