import { act, fireEvent, render, screen } from '@testing-library/react';
import { readFileSync } from 'fs';
import { join } from 'path';
import { Suspense } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import SubmissionPageContent, { type SubmissionDetail } from '@/app/[locale]/submission/[id]/SubmissionPageContent';
import EffectsToggle from '@/components/navbar/EffectsToggle';
import { SeasonalEffects } from '@/components/providers/SeasonalEffects';
import { greetingOf, SEASON_VIEW_KEY, type SeasonGreeting } from '@/lib/season';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(() => new Promise(() => {})), post: jest.fn() } }));
jest.mock('next/navigation', () => ({ useRouter: () => ({ push: jest.fn() }) }));
jest.mock('@/navigation', () => ({ usePathname: () => '/submission/7' }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: null, loading: false }) }));
jest.mock('@/contexts/WebSocketContext', () => ({ useWebSocketContext: () => ({ status: 'connected' }), useEventChannel: jest.fn() }));
jest.mock('@/components/exams/AttemptBar', () => ({ AttemptBar: () => null }));
jest.mock('@/components/contests/ContestBar', () => ({ ContestBar: () => null }));
jest.mock('@/components/submission/SubmissionSource', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/submission/TestCaseResults', () => ({ __esModule: true, default: () => null }));
jest.mock('@/lib/examLock', () => ({ useLock: () => null, useLeaveFor: jest.fn() }));
jest.mock('@/lib/examAttempts', () => ({ useRunningAttempt: () => null }));
jest.mock('@/hooks/useMediaQuery', () => ({ useMediaQuery: () => false }));

const USUAL = 'status.AC'; // jest.setup answers texts with their keys
const tet: SeasonGreeting = { season: 'tet', text: 'Chúc mừng năm mới!' };
const sub = {
    id: 7, problem: 'a', problem_name: 'A', user: 'an', date: '2026-12-29T10:00:00Z', language: 'CPP17', status: 'D', result: 'AC',
    points: 1, time: 0.1, memory: 1024, case_total: 0, test_cases: [], source: '',
} as unknown as SubmissionDetail;

let client: QueryClient;
const show = async (over: object = {}, greeting: SeasonGreeting | null = tet) => {
    client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const params = Promise.resolve({ id: '7' });
    await act(async () => {
        render(
            <QueryClientProvider client={client}>
                <SeasonalEffects season="tet" />
                <EffectsToggle season="tet" />
                <Suspense><SubmissionPageContent params={params} initial={{ ...sub, ...over }} greeting={greeting} /></Suspense>
            </QueryClientProvider>
        );
    });
};
const greeting = () => screen.queryByText(/Chúc mừng năm mới!/);
const usual = () => screen.getByText(USUAL, { selector: '.season-off *' });
/** By the style sheet; the page itself fades in. */
const displayed = (label: HTMLElement | null) => getComputedStyle(label!.closest('.season-on, .season-off')!).display !== 'none';
const nextLook = () => fireEvent.click(screen.getByRole('button', { name: 'holidayTheme' }));

// The rules that choose between the two labels are in the style sheet, so it is part of the test.
beforeAll(() => {
    const css = readFileSync(join(process.cwd(), 'src/app/[locale]/globals.css'), 'utf8');
    const rules = css.match(/^(\[data-season\] )?\.season-(on|off) \{[^}]*\}/gm);
    expect(rules).toHaveLength(3);
    const style = document.createElement('style');
    style.textContent = rules!.join('\n');
    document.head.append(style);
});
beforeEach(() => {
    localStorage.clear();
    document.documentElement.dataset.season = 'tet';
});

it('greets on an accepted submission, and still says that it is accepted', async () => {
    await show();
    expect(displayed(greeting())).toBe(true);
    expect(greeting()).toHaveTextContent('Chúc mừng năm mới! (AC)');
    expect(displayed(usual())).toBe(false);
    const label = greeting()!.closest('[title]')!;
    expect(label).toHaveAttribute('title', USUAL);
    expect(label).toHaveTextContent(`${USUAL}: Chúc mừng năm mới!`);
    expect(label.querySelector('img')).toHaveAttribute('src', '/static/seasonal/mai.svg');
    expect(label.closest('[data-badge]')).toHaveClass('bg-success');
    expect(label.closest('[data-badge]')).not.toHaveClass('greeting-arrives');
});

it('follows the theme button at once', async () => {
    await show();
    nextLook(); // nothing falls
    expect(document.documentElement).toHaveAttribute('data-season', 'tet');
    expect(displayed(greeting())).toBe(true);
    nextLook(); // the normal look
    expect(displayed(greeting())).toBe(false);
    expect(displayed(usual())).toBe(true);
    nextLook();
    expect(displayed(greeting())).toBe(true);
    expect(displayed(usual())).toBe(false);
});

it('does not greet a reader who came with the normal look', async () => {
    localStorage.setItem(SEASON_VIEW_KEY, 'none');
    delete document.documentElement.dataset.season; // the script in <head>
    await show();
    expect(displayed(greeting())).toBe(false);
    expect(displayed(usual())).toBe(true);
});

it.each([
    ['another result', { result: 'WA' }],
    ['a result that is held back', { held: true }],
    ['a held submission without its result', { held: true, status: 'SB', result: null }],
    ['a result on pretests', { is_pretested: true }],
])('does not greet on %s', async (_, over) => {
    await show(over);
    expect(greeting()).toBeNull();
});

it('shows the usual result without a greeting', async () => {
    await show({}, null);
    expect(screen.getByText(USUAL).closest('.season-off')).toBeNull();
    expect(greeting()).toBeNull();
});

it('moves once when the result comes in on the open page', async () => {
    await show({ status: 'G', result: null });
    expect(greeting()).toBeNull();
    await act(async () => { client.setQueryData(['submission', '7'], sub); });
    const arrived = await screen.findByText(/Chúc mừng năm mới!/);
    expect(arrived.closest('[data-badge]')).toHaveClass('greeting-arrives');
    // Otherwise it would move again when the theme is switched off and on.
    fireEvent.animationEnd(arrived.closest('[data-badge]')!);
    expect(arrived.closest('[data-badge]')).not.toHaveClass('greeting-arrives');
});

describe('greetingOf', () => {
    const themes = { greetings: { tet: { vi: 'Chúc', en: '' }, noel: { vi: '', en: 'Merry' } } };
    it('takes the language of the reader, and never the other one', () => {
        expect(greetingOf(themes, 'tet', 'vi')).toEqual({ season: 'tet', text: 'Chúc' });
        expect(greetingOf(themes, 'tet', 'en')).toBeNull();
        expect(greetingOf(themes, 'noel', 'en')).toEqual({ season: 'noel', text: 'Merry' });
        expect(greetingOf(themes, 'noel', 'vi')).toBeNull();
    });
    it('is none without a theme, and with an older API', () => {
        expect(greetingOf(themes, null, 'vi')).toBeNull();
        expect(greetingOf(themes, 'halloween', 'vi')).toBeNull();
        expect(greetingOf({ theme: 'tet' }, 'tet', 'vi')).toBeNull();
    });
});
