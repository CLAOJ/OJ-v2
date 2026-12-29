import { createElement } from 'react';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ContestsPageContent from '@/app/[locale]/contests/ContestsPageContent';
import api from '@/lib/api';

jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { rich: (key: string) => key }), useLocale: () => 'en' }));
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children), usePathname: () => '/contests' }));
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams('') }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/hooks/useJoinContest', () => ({ useJoinContest: () => ({ join: jest.fn(), isJoining: false, dialog: null }) }));
jest.mock('@/components/contests/RegisterButton', () => ({ RegisterButton: () => null }));

const base = { start_time: '2026-01-01T00:00:00Z', end_time: '2026-01-01T05:00:00Z', is_rated: false, user_count: 0, tags: [] };
const get = api.get as jest.Mock;
const show = () => render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><ContestsPageContent /></QueryClientProvider>);

beforeEach(() => {
    localStorage.clear();
    get.mockReset().mockResolvedValue({ data: { total: 3, results: [
        { ...base, key: 'a', name: 'Open' },
        { ...base, key: 'b', name: 'Secret', has_access_code: true, unlisted: true },
        { ...base, key: 'c', name: 'Club', is_private: true },
    ] } });
});

it('marks the contests that are not for everyone', async () => {
    show();
    const marks = async (name: string) => within((await screen.findByText(name)).closest('tr')!).queryAllByRole('img').map(i => i.getAttribute('aria-label'));
    expect(await marks('Open')).toEqual([]);
    expect(await marks('Secret')).toEqual(['needsCode', 'unlisted']);
    expect(await marks('Club')).toEqual(['private']);
});

it('hides them on request and remembers it', async () => {
    const { unmount } = show();
    await screen.findByText('Secret');
    expect(get.mock.calls[0][1].params).not.toHaveProperty('restricted');
    fireEvent.click(screen.getByRole('checkbox', { name: 'showRestricted' }));
    await waitFor(() => expect(get.mock.lastCall[1].params).toMatchObject({ restricted: 0, page: 1 }));
    unmount();
    show();
    expect(screen.getByRole('checkbox', { name: 'showRestricted' })).not.toBeChecked();
});

it('offers no way back into a strict contest that was left', async () => {
    const soon = new Date(Date.now() + 3_600_000).toISOString();
    get.mockResolvedValue({ data: { total: 1, results: [{ ...base, end_time: soon, key: 'a', name: 'Left', is_joined: true, left: true }] } });
    show();
    expect(await screen.findByText('leftNote')).toBeInTheDocument();
    expect(screen.queryByText('enter')).toBeNull();
    expect(screen.queryByText('join')).toBeNull();
    expect(screen.queryByText('active')).toBeNull();
});

it('says that their time is over, by the clock of the server', async () => {
    // This device is a day ahead: by its own clock the contest has ended.
    const at = (h: number) => new Date(Date.now() - 86_400_000 + h * 3_600_000).toISOString();
    get.mockResolvedValue({ data: { total: 1, now: at(0), results: [{ ...base, start_time: at(-1), end_time: at(1), key: 'a', name: 'Window', is_joined: true, time_up: true }] } });
    show();
    expect(await screen.findByText('timeUpNote')).toBeInTheDocument();
    expect(screen.queryByText('enter')).toBeNull();
    expect(screen.queryByText('virtualJoin')).toBeNull();
});
