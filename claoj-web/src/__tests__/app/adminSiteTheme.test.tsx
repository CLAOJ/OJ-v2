import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useTheme } from 'next-themes';
import { toast } from 'sonner';
import { adminSiteThemeApi } from '@/lib/adminApi';
import { formatShortDate } from '@/lib/date';
import { SEASONS } from '@/lib/season';
import SiteThemePage from '../../app/[locale]/admin/site-theme/page';

jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, args?: Record<string, unknown>) =>
        (args ? `${key} ${Object.values(args).join(' ')}` : key),
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn(), info: jest.fn() } }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { permissions: ['judge.change_miscconfig'] } }) }));
jest.mock('@/lib/adminApi', () => ({ adminSiteThemeApi: { get: jest.fn(), save: jest.fn() } }));
jest.mock('next-themes', () => ({ useTheme: jest.fn() }));

const siteThemeApi = adminSiteThemeApi as unknown as Record<'get' | 'save', jest.Mock>;
/** What the site itself is showing, so the preview boxes can follow it. */
const inMode = (mode: string) =>
    (useTheme as jest.MockedFunction<typeof useTheme>).mockReturnValue({ resolvedTheme: mode } as ReturnType<typeof useTheme>);

const row = (theme: string, start: string, end: string, yearly: boolean, from: string, until: string) =>
    ({ theme, start, end, yearly, from, until });

// Today is 2026-12-28: a yearly noel row runs now, a tet row is coming, and an
// older noel row is over, so the API leaves its from and until empty.
const config = () => ({
    mode: 'schedule',
    theme: 'default',
    today: '2026-12-28',
    active: 'noel',
    schedule: [
        row('noel', '12-20', '01-10', true, '2026-12-20', '2027-01-10'),
        row('tet', '2027-01-30', '2027-02-14', false, '2027-01-30', '2027-02-14'),
        row('noel', '2025-12-20', '2026-01-10', false, '', ''),
    ],
    suggested: [{ theme: 'halloween', start: '2027-10-25', end: '2027-10-31' }],
    english: ['valentine', 'noel'],
});

const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <SiteThemePage />
    </QueryClientProvider>
);
/** Waits for the loaded page: the mode radio is its first control. */
const open = () => screen.findByRole('radio', { name: 'modeSchedule' });

const type = (label: string, value: string) =>
    fireEvent.change(screen.getByLabelText(label), { target: { value } });
const click = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const tick = (label: string) => fireEvent.click(screen.getByLabelText(label));
const valueOf = (label: string) => (screen.getByLabelText(label) as HTMLInputElement).value;

const previewBoxes = () =>
    screen.getAllByText('previewButton').map(el => el.closest('[data-season]') as HTMLElement);

beforeEach(() => {
    jest.clearAllMocks();
    siteThemeApi.get.mockResolvedValue({ data: config() });
    inMode('light');
});

it('labels every row and names the theme that is running', async () => {
    show();
    expect(await screen.findByText('running')).toBeInTheDocument();
    expect(screen.getByText('upcoming')).toBeInTheDocument();
    expect(screen.getByText('past')).toBeInTheDocument();
    expect(screen.getByText(`activeSchedule names.noel ${formatShortDate('2027-01-10')}`)).toBeInTheDocument();
    expect(screen.getAllByRole('row')).toHaveLength(4); // header + three rows
});

it('marks a row it has edited as not saved', async () => {
    show();
    await open();
    type('start 1', '2026-12-29');
    expect(await screen.findByText('unsaved')).toBeInTheDocument();
    expect(screen.queryByText('running')).not.toBeInTheDocument();
});

it('unlocks the theme in manual mode and warns about the schedule it skips', async () => {
    show();
    await open();
    expect(screen.getByLabelText('theme')).toBeDisabled();
    fireEvent.click(screen.getByRole('radio', { name: 'modeManual' }));
    expect(screen.getByLabelText('theme')).toBeEnabled();
    expect(screen.getByText('manualWarning')).toBeInTheDocument();
    expect(screen.getByText(`manualSkips names.noel ${formatShortDate('2026-12-20')} ${formatShortDate('2027-01-10')}`)).toBeInTheDocument();
    expect(screen.getByLabelText('theme 1')).toBeEnabled();
});

it('leaves out the skipped schedule when no row has one', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: { ...config(), active: 'default', schedule: [row('noel', '2025-12-20', '2026-01-10', false, '', '')] },
    });
    show();
    await open();
    fireEvent.click(screen.getByRole('radio', { name: 'modeManual' }));
    expect(screen.getByText('manualWarning')).toBeInTheDocument();
    expect(screen.queryByText(/^manualSkips/)).not.toBeInTheDocument();
    expect(screen.getByText('activeDefault')).toBeInTheDocument();
});

it('saves the rows that are left and then shows what the API answered', async () => {
    const saved = { ...config(), schedule: [row('tet', '2027-03-01', '2027-03-07', true, '2027-03-01', '2027-03-07')] };
    siteThemeApi.save.mockResolvedValue({ data: saved });
    show();
    await open();
    click('add');
    // A new row is noel, today to today, not yearly.
    expect(valueOf('theme 4')).toBe('noel');
    expect(valueOf('start 4')).toBe('2026-12-28');
    expect(valueOf('end 4')).toBe('2026-12-28');
    expect((screen.getByLabelText('yearly 4') as HTMLInputElement).checked).toBe(false);
    type('theme 4', 'tet');
    type('start 4', '2027-03-01');
    type('end 4', '2027-03-07');
    tick('yearly 4');
    click('remove 1');
    click('save');

    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalledWith({
        mode: 'schedule',
        theme: 'default',
        schedule: [
            { theme: 'tet', start: '2027-01-30', end: '2027-02-14', yearly: false },
            { theme: 'noel', start: '2025-12-20', end: '2026-01-10', yearly: false },
            { theme: 'tet', start: '2027-03-01', end: '2027-03-07', yearly: true },
        ],
        english: ['valentine', 'noel'],
    }));
    expect(toast.success).toHaveBeenCalledWith('saved');
    expect(await screen.findByText('upcoming')).toBeInTheDocument();
    expect(screen.queryByText('unsaved')).not.toBeInTheDocument();
    expect(valueOf('start 1')).toBe('2027-03-01');
    expect(await screen.findAllByRole('row')).toHaveLength(2);
});

it('hints about a yearly tet row and saves it anyway', async () => {
    siteThemeApi.save.mockResolvedValue({ data: config() });
    show();
    await open();
    expect(screen.queryByText('lunarYearlyHint')).not.toBeInTheDocument();
    tick('yearly 2');
    expect(screen.getByText('lunarYearlyHint')).toBeInTheDocument();
    click('save');
    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalledWith({
        mode: 'schedule',
        theme: 'default',
        schedule: [
            { theme: 'noel', start: '12-20', end: '01-10', yearly: true },
            { theme: 'tet', start: '2027-01-30', end: '2027-02-14', yearly: true },
            { theme: 'noel', start: '2025-12-20', end: '2026-01-10', yearly: false },
        ],
        english: ['valentine', 'noel'],
    }));
});

it('keeps the unsaved rows when the API names the rows it refused', async () => {
    siteThemeApi.save.mockRejectedValue({ response: { data: { code: 'overlap', rows: [1, 3] } } });
    show();
    await open();
    type('start 1', '2026-12-29');
    click('save');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('error_overlap 1 3 names.noel'));
    expect(screen.getByText('unsaved')).toBeInTheDocument();
    expect(valueOf('start 1')).toBe('2026-12-29');
});

it('toasts the plain failure when the refusal names no code', async () => {
    siteThemeApi.save.mockRejectedValue(new Error('boom'));
    show();
    await open();
    click('save');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('saveFailed'));
    expect(siteThemeApi.save).toHaveBeenCalledTimes(1);
});

it('offers a retry and no Save when the load fails', async () => {
    siteThemeApi.get.mockRejectedValue({ response: { data: { error: 'gone' } } });
    show();
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    expect(screen.getByText('gone')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'save' })).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'retry' }));
    await waitFor(() => expect(siteThemeApi.get).toHaveBeenCalledTimes(2));
});

it('previews every theme, each in its own colours', async () => {
    show();
    await open();
    expect(previewBoxes().map(b => b.getAttribute('data-season'))).toEqual(Object.keys(SEASONS));
});

it('adds a yearly row with the usual days from the card of a theme', async () => {
    show();
    await open();
    click('schedule: names.halloween');
    expect([valueOf('theme 4'), valueOf('start 4'), valueOf('end 4')]).toEqual(['halloween', '2027-10-25', '2027-10-31']);
    expect(screen.getByLabelText('yearly 4')).toBeChecked();
    expect(toast.info).toHaveBeenCalledWith('scheduled names.halloween');
    // No usual days are left for the others, so they have no button.
    expect(screen.getAllByRole('button', { name: /^schedule: / })).toHaveLength(1);
});

it('calls the row Tet takes the place of skipped', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: {
            ...config(), today: '2029-02-14', active: 'tet',
            schedule: [
                row('valentine', '2027-02-13', '2027-02-14', true, '2029-02-13', '2029-02-14'),
                row('tet', '2027-01-23', '2027-02-12', true, '2029-01-30', '2029-02-19'),
            ],
        },
    });
    show();
    await open();
    expect(screen.getByText(`activeSchedule names.tet ${formatShortDate('2029-02-19')}`)).toBeInTheDocument();
    expect(screen.getAllByRole('row').slice(1).map(r => r.querySelectorAll('td')[5].textContent)).toEqual(['skipped', 'running']);
    expect(screen.getByText('valentineHint')).toBeInTheDocument();
});

const cardOf = (el: HTMLElement) => el.parentElement?.parentElement as HTMLElement;

it('marks only the theme that is running', async () => {
    show();
    await open();
    const badges = screen.getAllByText('showing');
    expect(badges).toHaveLength(1);
    // The badge sits in the card of the theme the site is showing, here noel.
    expect(cardOf(badges[0])).toContainElement(previewBoxes().find(b => b.dataset.season === 'noel')!);
});

it('paints the preview boxes in the mode the site is in', async () => {
    show();
    await open();
    inMode('dark');
    show();
    await waitFor(() => expect(screen.getAllByText('previewButton')).toHaveLength(2 * Object.keys(SEASONS).length));
    const boxes = previewBoxes();
    // The first page was opened while the site was in light mode, the second in dark.
    expect(boxes[0]).toHaveClass('light');
    expect(boxes[boxes.length - 1]).not.toHaveClass('light');
});

it('calls a row that a hand-picked look steps over skipped', async () => {
    siteThemeApi.get.mockResolvedValue({ data: { ...config(), mode: 'manual', theme: 'tet', active: 'tet' } });
    show();
    await open();
    expect(screen.getByText('skipped')).toBeInTheDocument();
    expect(screen.queryByText('running')).not.toBeInTheDocument();
});

it('leaves the labels alone while the radio is only being changed', async () => {
    show();
    await open();
    fireEvent.click(screen.getByRole('radio', { name: 'modeManual' }));
    expect(screen.getByText('running')).toBeInTheDocument();
    expect(screen.queryByText('skipped')).not.toBeInTheDocument();
});

it('explains the days of each lunar theme, and of Giỗ Tổ beside 30/4', async () => {
    const withRows = (...themes: string[]) => siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: themes.map(theme => row(theme, '2027-04-14', '2027-04-16', true, '2027-04-14', '2027-04-16')) },
    });
    for (const theme of ['tet', 'hung-kings', 'mid-autumn']) {
        withRows(theme);
        const { unmount } = show();
        await open();
        expect(screen.getByText('lunarYearlyHint')).toBeInTheDocument();
        expect(screen.queryByText('hungKingsHint')).not.toBeInTheDocument();
        unmount();
    }
    withRows('reunification', 'hung-kings');
    show();
    await open();
    expect(screen.getByText('hungKingsHint')).toBeInTheDocument();
});

it('names the festival a refused lunar row misses, and keeps the row', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: [row('mid-autumn', '2027-09-10', '2027-09-15', true, '2027-09-10', '2027-09-15')] },
    });
    siteThemeApi.save.mockRejectedValue({ response: { data: { code: 'lunar', rows: [1] } } });
    show();
    await open();
    type('end 1', '2027-09-14');
    click('save');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('error_lunar 1 0 names.mid-autumn'));
    expect(valueOf('end 1')).toBe('2027-09-14');
});

it('lists the themes in calendar order, 27/7 without falling pictures', async () => {
    show();
    await open();
    const order = previewBoxes().map(b => b.dataset.season);
    expect(order).toEqual(['tet', 'valentine', 'women-day', 'hung-kings', 'reunification', 'birthday', 'martyrs-day', 'independence',
        'mid-autumn', 'vn-women-day', 'halloween', 'teacher-day', 'culture-day', 'noel']);
    const falling = (season: string) => previewBoxes()[order.indexOf(season)].querySelectorAll('img.size-5').length;
    expect([falling('martyrs-day'), falling('mid-autumn')]).toEqual([0, 2]);
});

it('ticks the themes for English users, saves them and says when the chosen one is not among them', async () => {
    siteThemeApi.save.mockResolvedValue({ data: { ...config(), english: ['valentine', 'tet'] } });
    show();
    await open();
    const box = (theme: string) => screen.getByRole('checkbox', { name: `names.${theme}` }) as HTMLInputElement;
    expect([box('noel').checked, box('tet').checked]).toEqual([true, false]);
    fireEvent.click(box('noel'));
    fireEvent.click(box('tet'));

    fireEvent.click(screen.getByRole('radio', { name: 'modeManual' }));
    expect(screen.queryByText(/^manualNotEnglish/)).not.toBeInTheDocument(); // the normal look
    type('theme', 'noel');
    expect(screen.getByText('manualNotEnglish names.noel')).toBeInTheDocument();
    type('theme', 'tet');
    expect(screen.queryByText(/^manualNotEnglish/)).not.toBeInTheDocument();

    click('save');
    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalledWith(expect.objectContaining({ english: ['valentine', 'tet'] })));
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    expect([box('valentine').checked, box('tet').checked, box('noel').checked]).toEqual([true, true, false]);
});
