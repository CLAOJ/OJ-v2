import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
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
let mockPermissions = ['judge.change_miscconfig'];
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { permissions: mockPermissions } }) }));
jest.mock('@/lib/adminApi', () => ({ adminSiteThemeApi: { get: jest.fn(), save: jest.fn(), preview: jest.fn() } }));
jest.mock('next-themes', () => ({ useTheme: jest.fn() }));

const siteThemeApi = adminSiteThemeApi as unknown as Record<'get' | 'save' | 'preview', jest.Mock>;
/** What the site itself is showing, so the preview boxes can follow it. */
const inMode = (mode: string) =>
    (useTheme as jest.MockedFunction<typeof useTheme>).mockReturnValue({ resolvedTheme: mode } as ReturnType<typeof useTheme>);

const row = (theme: string, start: string, end: string, yearly: boolean, from: string, until: string, lunar = false) =>
    ({ theme, start, end, yearly, lunar, from, until });

/** The same words for every theme, but none for the day of remembrance. */
const usualGreetings = () => Object.fromEntries(Object.keys(SEASONS).map(s => [s, s === 'martyrs-day' ? { vi: '', en: '' } : { vi: `vi ${s}`, en: `en ${s}` }]));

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
    suggested: [
        { theme: 'hung-kings', start: '03-08', end: '03-10', lunar: true },
        { theme: 'halloween', start: '10-25', end: '10-31', lunar: false },
    ],
    english: ['valentine', 'noel'],
    lunar_last_year: 2099,
    greetings: usualGreetings(),
    default_greetings: usualGreetings(),
    greeting_max: 40,
});

/** What the API says of one row; the page only passes it on. */
const worked = (over = {}) => ({
    code: '', from: '2027-04-14', until: '2027-04-16',
    dated: { start: '2027-04-14', end: '2027-04-16' }, switched: { start: '03-08', end: '03-10' }, ...over,
});
/** The preview answers `first` for the first row, and the plain answer for the others. */
const previewAnswers = (first = {}, clashes: unknown[] = []) => siteThemeApi.preview.mockImplementation(
    async (rows: unknown[]) => ({ data: { rows: rows.map((_, i) => worked(i === 0 ? first : {})), clashes } }));

const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <SiteThemePage />
    </QueryClientProvider>
);
/** Waits for the loaded page: the mode radio is its first control. */
const open = () => screen.findByRole('radio', { name: 'modeSchedule' });

/** The schedule. jsdom takes long to look for a label among the fields of all greetings. */
const rows = () => within(document.querySelector('table')!);
const type = (label: string, value: string) =>
    fireEvent.change(rows().getByLabelText(label), { target: { value } });
const click = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const tick = (label: string) => fireEvent.click(rows().getByLabelText(label));
const valueOf = (label: string) => (rows().getByLabelText(label) as HTMLInputElement).value;
/** Days without a date input: a yearly or lunar row. */
const setDay = (label: string, day: string, month: string) => { type(`${label} day`, day); type(`${label} month`, month); };
const dayOf = (label: string) => `${valueOf(`${label} day`)}/${valueOf(`${label} month`)}`;

const previewBoxes = () =>
    screen.getAllByText('previewButton').map(el => el.closest('[data-season]') as HTMLElement);

beforeEach(() => {
    mockPermissions = ['judge.change_miscconfig'];
    jest.clearAllMocks();
    siteThemeApi.get.mockResolvedValue({ data: config() });
    previewAnswers();
    inMode('light');
});

it('labels every row and names the theme that is running', async () => {
    show();
    expect(await screen.findByText('running')).toBeInTheDocument();
    expect(screen.getByText('upcoming')).toBeInTheDocument();
    expect(screen.getByText('past')).toBeInTheDocument();
    expect(screen.getByText('activeSchedule names.noel 10/01')).toBeInTheDocument();
    expect(screen.getAllByRole('row')).toHaveLength(4); // header + three rows
});

it('marks a row it has edited as not saved', async () => {
    show();
    await open();
    setDay('start 1', '29', '12');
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
    expect(screen.getByText('manualSkips names.noel 20/12 10/01')).toBeInTheDocument();
    expect(rows().getByLabelText('theme 1')).toBeEnabled();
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
    expect((rows().getByLabelText('yearly 4') as HTMLInputElement).checked).toBe(false);
    type('theme 4', 'tet');
    type('start 4', '2027-03-01');
    type('end 4', '2027-03-07');
    tick('yearly 4');
    expect([dayOf('start 4'), dayOf('end 4')]).toEqual(['01/03', '07/03']);
    expect(rows().queryByLabelText('start 4 year')).not.toBeInTheDocument();
    click('remove 1');
    click('save');

    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalledWith({
        mode: 'schedule',
        theme: 'default',
        schedule: [
            { theme: 'tet', start: '2027-01-30', end: '2027-02-14', yearly: false, lunar: false },
            { theme: 'noel', start: '2025-12-20', end: '2026-01-10', yearly: false, lunar: false },
            { theme: 'tet', start: '03-01', end: '03-07', yearly: true, lunar: false },
        ],
        english: ['valentine', 'noel'], greetings: usualGreetings(),
    }));
    expect(toast.success).toHaveBeenCalledWith('saved');
    expect(await screen.findByText('upcoming')).toBeInTheDocument();
    expect(screen.queryByText('unsaved')).not.toBeInTheDocument();
    expect(dayOf('start 1')).toBe('01/03');
    expect(await screen.findAllByRole('row')).toHaveLength(2);
});

it('warns about a yearly row of a lunar festival on solar days and saves it anyway', async () => {
    siteThemeApi.save.mockResolvedValue({ data: config() });
    show();
    await open();
    type('theme 2', 'hung-kings'); // a saved row keeps its days
    expect(valueOf('start 2')).toBe('2027-01-30');
    expect(screen.queryByText(/^solarFestival/)).not.toBeInTheDocument();
    tick('yearly 2');
    expect(screen.getByText('solarFestival 2')).toBeInTheDocument();
    click('save');
    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalledWith({
        mode: 'schedule',
        theme: 'default',
        schedule: [
            { theme: 'noel', start: '12-20', end: '01-10', yearly: true, lunar: false },
            { theme: 'hung-kings', start: '01-30', end: '02-14', yearly: true, lunar: false },
            { theme: 'noel', start: '2025-12-20', end: '2026-01-10', yearly: false, lunar: false },
        ],
        english: ['valentine', 'noel'], greetings: usualGreetings(),
    }));
});

it('sends an untouched yearly row back with the year of its first run', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: [row('hung-kings', '2028-03-08', '2028-03-10', true, '2028-04-02', '2028-04-04', true)] },
    });
    siteThemeApi.save.mockResolvedValue({ data: config() });
    show();
    await open();
    expect([dayOf('start 1'), dayOf('end 1')]).toEqual(['08/03', '10/03']);
    click('save');
    const sent = (n: number) => siteThemeApi.save.mock.calls[n][0].schedule[0];
    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalled());
    expect(sent(0)).toMatchObject({ start: '2028-03-08', end: '2028-03-10' });
});

it('shows the solar days of a lunar row, without a year when it is yearly', async () => {
    const lunarRow = (yearly: boolean) => siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: [row('hung-kings', '2027-03-08', '2027-03-10', yearly, '2027-04-14', '2027-04-16', true)] },
    });
    lunarRow(true);
    const { unmount } = show();
    await open();
    expect(await screen.findByText('solarDay 14/04')).toBeInTheDocument();
    expect(screen.getByText('solarDay 16/04')).toBeInTheDocument();
    expect(rows().getByLabelText('lunar 1')).toBeChecked();
    expect(screen.getByText('lunarHint 2099')).toBeInTheDocument();
    unmount();

    lunarRow(false);
    show();
    await open();
    expect(await screen.findByText(`solarDay ${formatShortDate('2027-04-14')}`)).toBeInTheDocument();
    expect(valueOf('start 1 year')).toBe('2027');
    type('start 1 year', '2028');
    expect(valueOf('start 1 year')).toBe('2028');
    expect(screen.queryByText(/^solarDay/)).not.toBeInTheDocument(); // not of the new days yet
});

it('says why the solar days are missing and keeps what was typed', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: [row('hung-kings', '03-08', '03-10', true, '2027-04-14', '2027-04-16', true)] },
    });
    previewAnswers({ code: 'date', from: '', until: '' });
    const { unmount } = show();
    await open();
    expect(await screen.findByText('error_date 1')).toBeInTheDocument();
    expect(dayOf('start 1')).toBe('08/03');
    unmount();

    siteThemeApi.preview.mockRejectedValue(new Error('offline'));
    show();
    await open();
    expect(await screen.findByText('previewFailed')).toBeInTheDocument();
    expect(screen.getByText('clashFailed')).toBeInTheDocument();
    expect(dayOf('start 1')).toBe('08/03');
});

it('turns the days over with the calendar switch and with "every year"', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: [row('hung-kings', '04-14', '04-16', true, '2027-04-14', '2027-04-16')] },
    });
    show();
    await open();
    tick('lunar 1');
    await waitFor(() => expect(dayOf('start 1')).toBe('08/03'));
    expect(siteThemeApi.preview).toHaveBeenCalledWith([{ theme: 'hung-kings', start: '04-14', end: '04-16', yearly: true, lunar: false }]);
    expect(dayOf('end 1')).toBe('10/03');
    expect(rows().getByLabelText('lunar 1')).toBeChecked();

    previewAnswers({ dated: { start: '2027-03-08', end: '2027-03-10' } });
    tick('yearly 1');
    await waitFor(() => expect(valueOf('start 1 year')).toBe('2027'));
    expect(dayOf('start 1')).toBe('08/03');
    expect(rows().getByLabelText('yearly 1')).not.toBeChecked();
});

it('leaves a row alone when its days cannot be turned over', async () => {
    show();
    await open();
    previewAnswers({ code: 'order', switched: { start: '', end: '' } });
    tick('lunar 2');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('error_order 2'));
    previewAnswers({ switched: { start: '', end: '' } }); // outside the lunar table
    tick('lunar 2');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('error_date 2'));
    siteThemeApi.preview.mockRejectedValue(new Error('offline'));
    tick('lunar 2');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('previewFailed'));
    expect(rows().getByLabelText('lunar 2')).not.toBeChecked();
    expect(valueOf('start 2')).toBe('2027-01-30');
});

it('turns the switch on when a lunar theme is chosen in a new row', async () => {
    show();
    await open();
    click('add');
    expect(rows().getByLabelText('lunar 4')).not.toBeChecked();
    type('theme 4', 'hung-kings');
    expect(rows().getByLabelText('lunar 4')).toBeChecked();
    expect([dayOf('start 4'), dayOf('end 4')]).toEqual(['08/03', '10/03']);
    type('theme 4', 'halloween');
    expect(rows().getByLabelText('lunar 4')).not.toBeChecked();
    expect(dayOf('start 4')).toBe('25/10');
});

it('turns typed days over when a new row gets a lunar theme, instead of replacing them', async () => {
    show();
    await open();
    click('add');
    type('start 4', '2027-04-10');
    type('end 4', '2027-04-16');
    previewAnswers({ switched: { start: '2027-03-04', end: '2027-03-10' } });
    type('theme 4', 'hung-kings');
    await waitFor(() => expect(rows().getByLabelText('lunar 4')).toBeChecked());
    expect(siteThemeApi.preview).toHaveBeenCalledWith([{ theme: 'hung-kings', start: '2027-04-10', end: '2027-04-16', yearly: false, lunar: false }]);
    expect([dayOf('start 4'), dayOf('end 4'), valueOf('start 4 year')]).toEqual(['04/03', '10/03', '2027']);
    expect(rows().getByLabelText('yearly 4')).not.toBeChecked();
});

it('says until when the theme shows when a row above takes over', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: { ...config(), schedule: [
            row('tet', '2027-01-05', '2027-01-08', false, '2027-01-05', '2027-01-08'),
            row('noel', '12-20', '01-10', true, '2026-12-20', '2027-01-10'),
        ] },
    });
    show();
    await open();
    expect(screen.getByText('activeSchedule names.noel 04/01')).toBeInTheDocument();
});

it('moves a row with its button, which keeps the focus', async () => {
    siteThemeApi.save.mockResolvedValue({ data: config() });
    show();
    await open();
    expect(screen.getByRole('button', { name: 'moveUp 1' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'moveDown 3' })).toBeDisabled();
    click('moveDown 1');
    expect([valueOf('theme 1'), valueOf('theme 2')]).toEqual(['tet', 'noel']);
    expect(screen.getByRole('button', { name: 'moveDown 2' })).toHaveFocus();
    expect(screen.getAllByText('unsaved')).toHaveLength(2);
    click('save');
    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalled());
    expect(siteThemeApi.save.mock.calls[0][0].schedule.map((r: { start: string }) => r.start)).toEqual(['2027-01-30', '12-20', '2025-12-20']);
});

it('warns about days that two rows share, and lets them be saved', async () => {
    previewAnswers({}, [
        { rows: [1, 2], from: '2027-02-13', until: '2027-02-14' },
        { rows: [2, 3], from: '2027-02-14', until: '2027-02-14' },
    ]);
    siteThemeApi.save.mockResolvedValue({ data: config() });
    show();
    await open();
    expect(await screen.findByText('clash 1 names.noel 2 names.tet 13/02 – 14/02')).toBeInTheDocument();
    expect(screen.getByText('clash 2 names.tet 3 names.noel 14/02')).toBeInTheDocument();
    click('remove 3');
    expect(screen.queryByText(/^clash/)).not.toBeInTheDocument(); // the answer was for other rows
    click('save');
    await waitFor(() => expect(toast.success).toHaveBeenCalledWith('saved'));
});

it('keeps the unsaved rows when the API names the rows it refused', async () => {
    siteThemeApi.save.mockRejectedValue({ response: { data: { code: 'order', rows: [2] } } });
    show();
    await open();
    type('start 2', '2027-03-29');
    click('save');
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('error_order 2'));
    expect(screen.getByText('unsaved')).toBeInTheDocument();
    expect(valueOf('start 2')).toBe('2027-03-29');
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
    expect([valueOf('theme 4'), dayOf('start 4'), dayOf('end 4')]).toEqual(['halloween', '25/10', '31/10']);
    expect(rows().getByLabelText('yearly 4')).toBeChecked();
    expect(toast.info).toHaveBeenCalledWith('scheduled names.halloween');
    click('schedule: names.hung-kings');
    expect(rows().getByLabelText('lunar 5')).toBeChecked();
    expect(dayOf('end 5')).toBe('10/03');
});

it('calls a row skipped when a row above it shows', async () => {
    siteThemeApi.get.mockResolvedValue({
        data: {
            ...config(), today: '2029-02-14', active: 'tet',
            schedule: [
                row('tet', '12-16', '01-07', true, '2029-01-30', '2029-02-19', true),
                row('valentine', '02-13', '02-14', true, '2029-02-13', '2029-02-14'),
            ],
        },
    });
    show();
    await open();
    expect(screen.getByText('activeSchedule names.tet 19/02')).toBeInTheDocument();
    expect(screen.getAllByRole('row').slice(1).map(r => r.querySelectorAll('td')[6].textContent)).toEqual(['running', 'skipped']);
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
    expect(previewBoxes()[0]).toHaveClass('light');
    inMode('dark');
    show();
    await waitFor(() => expect(screen.getAllByText('previewButton')).toHaveLength(2 * Object.keys(SEASONS).length));
    const boxes = previewBoxes();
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

it('lists the themes in calendar order, 27/7 without falling pictures', async () => {
    show();
    await open();
    const order = previewBoxes().map(b => b.dataset.season);
    expect(order).toEqual(['tet', 'valentine', 'women-day', 'hung-kings', 'reunification', 'birthday', 'martyrs-day', 'independence',
        'mid-autumn', 'vn-women-day', 'halloween', 'teacher-day', 'culture-day', 'noel']);
    const falling = (season: string) => previewBoxes()[order.indexOf(season)].querySelectorAll('.ml-auto img').length;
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
    fireEvent.change(screen.getByLabelText('theme'), { target: { value: 'noel' } });
    expect(screen.getByText('manualNotEnglish names.noel')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('theme'), { target: { value: 'tet' } });
    expect(screen.queryByText(/^manualNotEnglish/)).not.toBeInTheDocument();

    click('save');
    await waitFor(() => expect(siteThemeApi.save).toHaveBeenCalledWith(expect.objectContaining({ english: ['valentine', 'tet'] })));
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    expect([box('valentine').checked, box('tet').checked, box('noel').checked]).toEqual([true, true, false]);
});

describe('greetings', () => {
    // By its name: the fields of all cards have the same labels.
    const card = (season: string) => within(screen.getByRole('group', { name: `names.${season}` }));
    const field = (season: string, language: string) => card(season).getByLabelText(`greeting_${language}`);
    const write = (season: string, language: string, value: string) => fireEvent.change(field(season, language), { target: { value } });

    it('shows what is in force, previews what is typed and saves it with the schedule', async () => {
        siteThemeApi.save.mockResolvedValue({ data: { ...config(), greetings: { ...usualGreetings(), tet: { vi: 'An khang!', en: '' } } } });
        show();
        await open();
        expect(field('tet', 'vi')).toHaveValue('vi tet');
        expect(card('tet').queryByRole('button', { name: 'greetingReset' })).toBeNull();
        write('tet', 'vi', 'An khang! ');
        write('tet', 'en', '');
        expect(card('tet').getByText('An khang!', { exact: false, selector: '.season-on span' })).toBeInTheDocument();
        expect(card('tet').getByText('greetingLeft 31')).toBeInTheDocument();
        expect(card('tet').getByText('greetingNone_en')).toBeInTheDocument();
        click('save');
        await waitFor(() => expect(toast.success).toHaveBeenCalledWith('saved'));
        const sent = siteThemeApi.save.mock.calls[0][0];
        expect(sent.greetings).toEqual({ ...usualGreetings(), tet: { vi: 'An khang! ', en: '' } });
        expect(sent.schedule).toHaveLength(3);
        expect(field('tet', 'vi')).toHaveValue('An khang!');
    });

    it('brings the default back', async () => {
        siteThemeApi.get.mockResolvedValue({ data: { ...config(), greetings: { ...usualGreetings(), noel: { vi: '', en: 'en noel' } } } });
        show();
        await open();
        fireEvent.click(card('noel').getByRole('button', { name: 'greetingReset' }));
        expect(field('noel', 'vi')).toHaveValue('vi noel');
        expect(card('noel').queryByRole('button', { name: 'greetingReset' })).toBeNull();
    });

    it('counts characters, and keeps what the API refused', async () => {
        siteThemeApi.save.mockRejectedValue({ response: { data: { code: 'greeting', rows: [], theme: 'noel', language: 'en' } } });
        show();
        await open();
        const long = '🎄'.repeat(41);
        write('noel', 'en', long);
        expect(card('noel').getByText('greetingOver 1')).toBeInTheDocument();
        expect(field('noel', 'en')).toHaveAttribute('aria-invalid', 'true');
        click('save');
        await waitFor(() => expect(toast.error).toHaveBeenCalledWith('error_greeting greeting_en names.noel 40'));
        expect(field('noel', 'en')).toHaveValue(long);
    });

    it('says why the day of remembrance has none', async () => {
        show();
        await open();
        expect(card('martyrs-day').getByText('greetingRemembrance')).toBeInTheDocument();
        expect(screen.getAllByText('greetingRemembrance')).toHaveLength(1);
        write('martyrs-day', 'vi', 'x');
        fireEvent.click(card('martyrs-day').getByRole('button', { name: 'greetingClear' }));
        expect(field('martyrs-day', 'vi')).toHaveValue('');
    });

    it('is read-only for people who may only view the page', async () => {
        mockPermissions = ['judge.view_miscconfig'];
        siteThemeApi.get.mockResolvedValue({ data: { ...config(), greetings: { ...usualGreetings(), noel: { vi: '', en: 'x' } } } });
        show();
        await open();
        expect(field('noel', 'en')).toBeDisabled();
        expect(screen.queryByRole('button', { name: 'greetingReset' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'save' })).toBeNull();
    });
});
