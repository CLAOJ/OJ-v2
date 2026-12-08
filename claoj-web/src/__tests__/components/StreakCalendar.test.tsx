import { render, screen, fireEvent, act, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import { StreakCalendar, StreakCalendarView, monthGrid, levelOf } from '@/components/streak/StreakCalendar';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
import type { UserStreak } from '@/types';

jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, values?: Record<string, unknown>) =>
        values ? `${key}:${JSON.stringify(values)}` : key,
    useLocale: () => 'en',
}));

const streak = (over: Partial<UserStreak> = {}): UserStreak => ({
    current: 6, longest: 10, freezes: 0, state: 'normal', grace_until: null, solved_today: true,
    frozen_days: ['2026-12-02'],
    solved_counts: { '2026-12-01': 1, '2026-12-03': 4, '2025-06-10': 1 },
    today: '2026-12-08',
    day_ends_at: new Date(Date.now() + 3600_000).toISOString(),
    ...over,
});

describe('monthGrid', () => {
    it('lays December 2026 out Monday-first (it starts on a Tuesday)', () => {
        const grid = monthGrid(2026, 11);
        expect(grid[0]).toEqual([null, 1, 2, 3, 4, 5, 6]);
        expect(grid[grid.length - 1]).toEqual([28, 29, 30, 31, null, null, null]);
        grid.forEach(row => expect(row).toHaveLength(7));
    });

    it('needs six rows for August 2026 (31 days, starts on a Saturday)', () => {
        expect(monthGrid(2026, 7)).toHaveLength(6);
    });
});

describe('levelOf', () => {
    it('follows the activity heatmap: 0 for none, else ceil(count / max * 4)', () => {
        expect(levelOf(0, 4)).toBe(0);
        expect(levelOf(1, 4)).toBe(1);
        expect(levelOf(4, 4)).toBe(4);
        expect(levelOf(1, 100)).toBe(1);
    });
});

describe('StreakCalendarView', () => {
    it('shades days by new problems, marks frozen days and shows the streak', () => {
        render(<StreakCalendarView streak={streak()} onDayEnd={jest.fn()} />);
        const day = (n: number) => screen.getByTestId(`day-${n}`);
        expect(day(1)).toHaveAttribute('data-level', '1');
        expect(day(3)).toHaveAttribute('data-level', '4');
        expect(day(2)).toHaveAttribute('data-frozen', 'true');
        expect(day(2)).toHaveAttribute('data-level', '0');
        expect(day(1)).toHaveAttribute('title', 'newProblems:{"n":1}');
        expect(day(8)).toHaveAttribute('data-today', 'true');
        expect(screen.getByText(/"n":6/)).toBeInTheDocument();
        expect(screen.getByText(/"n":10/)).toBeInTheDocument();
        expect(screen.getByText(/\d{2}:\d{2}:\d{2}/)).toBeInTheDocument();
    });

    it('goes back freely even with no solves, showing empty months, but not past today', () => {
        render(<StreakCalendarView streak={streak({ solved_counts: {}, frozen_days: [] })} onDayEnd={jest.fn()} />);
        const prev = screen.getByRole('button', { name: 'prevMonth' });
        const next = screen.getByRole('button', { name: 'nextMonth' });
        expect(screen.getByRole('heading')).toHaveTextContent('December 2026');
        expect(prev).not.toBeDisabled();
        expect(next).toBeDisabled();

        fireEvent.click(prev);
        fireEvent.click(prev);
        expect(screen.getByRole('heading')).toHaveTextContent('October 2026');
        expect(prev).not.toBeDisabled();
        expect(screen.getByTestId('day-10')).toHaveAttribute('data-level', '0');

        fireEvent.click(next);
        expect(screen.getByRole('heading')).toHaveTextContent('November 2026');
    });

    it('shows past solves when going back', () => {
        render(<StreakCalendarView streak={streak()} onDayEnd={jest.fn()} />);
        const prev = screen.getByRole('button', { name: 'prevMonth' });
        for (let i = 0; i < 18; i++) fireEvent.click(prev); // back to June 2025
        expect(screen.getByRole('heading')).toHaveTextContent('June 2025');
        expect(screen.getByTestId('day-10')).toHaveAttribute('data-level', '4');
    });

    it('never shows a negative countdown and reports the day end', () => {
        const onDayEnd = jest.fn();
        render(<StreakCalendarView streak={streak({ day_ends_at: new Date(Date.now() - 1000).toISOString() })} onDayEnd={onDayEnd} />);
        expect(screen.getByText(/00:00:00/)).toBeInTheDocument();
        expect(onDayEnd).toHaveBeenCalled();
    });
});

describe('StreakCalendar review fixes', () => {
    afterEach(() => jest.useRealTimers());

    it('keeps asking for the new day every 5 s while the server still sends the old one', () => {
        jest.useFakeTimers();
        const onDayEnd = jest.fn();
        render(<StreakCalendarView streak={streak({ day_ends_at: new Date(Date.now() - 1000).toISOString() })} onDayEnd={onDayEnd} />);
        expect(onDayEnd).toHaveBeenCalledTimes(1);
        act(() => { jest.advanceTimersByTime(5000); });
        expect(onDayEnd).toHaveBeenCalledTimes(2);
    });

    it('refetches on mount even when the cached streak is still fresh', async () => {
        const client = new QueryClient({ defaultOptions: { queries: { staleTime: 5 * 60_000, retry: false } } });
        client.setQueryData(['user', 'me', 'streak'], streak());
        (api.get as jest.Mock).mockResolvedValue({ data: streak({ current: 7 }) });
        render(<QueryClientProvider client={client}><StreakCalendar username="me" /></QueryClientProvider>);
        await waitFor(() => expect(api.get).toHaveBeenCalledWith('/user/me/streak'));
    });
});
