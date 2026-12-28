import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { toast } from 'sonner';
import { adminSiteThemeApi } from '@/lib/adminApi';
import SiteThemesPage from '../../app/[locale]/admin/site-themes/page';

jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, args?: Record<string, unknown>) => (args ? `${key} ${Object.values(args).join(' ')}` : key),
}));
jest.mock('next-themes', () => ({ useTheme: () => ({ resolvedTheme: 'light' }) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/adminApi', () => ({ adminSiteThemeApi: { get: jest.fn(), save: jest.fn() } }));

const themeApi = adminSiteThemeApi as unknown as Record<'get' | 'save', jest.Mock>;
const themes = { tet: { auto: false, from: -14, to: 6 }, noel: { auto: false, from: 1215, to: 1226 } };
// `easter`: a theme of a newer server that this page has no look for.
const settings = { manual: 'tet', themes, order: ['tet', 'noel', 'easter'], showing: 'tet', next_tet: '2027-02-06' };

const show = async () => {
    render(
        <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
            <SiteThemesPage />
        </QueryClientProvider>
    );
    await screen.findByRole('status');
};
const card = (key: string) => within(screen.getByRole('region', { name: `names.${key}` }));
const press = (element: HTMLElement) => act(async () => { fireEvent.click(element); });

beforeEach(() => {
    jest.clearAllMocks();
    themeApi.get.mockResolvedValue({ data: settings });
    themeApi.save.mockImplementation(async (sent) => ({ data: { ...settings, ...sent, showing: sent.manual || 'default' } }));
});

it('says what is showing, and turns a theme off or another one on', async () => {
    await show();
    expect(screen.getAllByRole('region')).toHaveLength(2);
    expect(screen.getByRole('status')).toHaveTextContent('statusManual names.tet');
    await press(card('tet').getByRole('switch', { name: 'showNow' }));
    expect(themeApi.save).toHaveBeenLastCalledWith({ manual: '', themes });
    expect(await screen.findByText('statusNone')).toBeInTheDocument();
    await press(card('noel').getByRole('switch', { name: 'showNow' }));
    expect(themeApi.save).toHaveBeenLastCalledWith({ manual: 'noel', themes });
    expect(await card('noel').findByText('showingBadge')).toBeInTheDocument();
});

it('saves the picked days, and keeps the day inside a shorter month', async () => {
    await show();
    fireEvent.change(card('noel').getByLabelText('to: day'), { target: { value: '31' } });
    fireEvent.change(card('noel').getByLabelText('to: month'), { target: { value: '2' } });
    await press(card('noel').getByRole('button', { name: 'saveDays' }));
    expect(themeApi.save).toHaveBeenLastCalledWith({ manual: 'tet', themes: { ...themes, noel: { auto: false, from: 1215, to: 229 } } });
    await waitFor(() => expect(card('noel').queryByRole('button', { name: 'saveDays' })).toBeNull());
    // Turning the days on keeps them.
    await press(card('noel').getByRole('switch', { name: 'showByDate' }));
    expect(themeApi.save.mock.lastCall[0].themes.noel).toEqual({ auto: true, from: 1215, to: 229 });
});

it('counts the days of Tet from the lunar new year', async () => {
    await show();
    expect(card('tet').getByText('tetHint 06/02/2027 23/01/2027 12/02/2027')).toBeInTheDocument();
    const before = card('tet').getByLabelText('daysBefore');
    for (const bad of ['', '31', '1.5', '-5']) {
        fireEvent.change(before, { target: { value: bad } });
        expect(card('tet').getByRole('button', { name: 'saveDays' })).toBeDisabled();
        expect(before).toHaveAccessibleDescription('tetInvalid 30');
    }
    fireEvent.change(before, { target: { value: '7' } });
    await press(card('tet').getByRole('button', { name: 'saveDays' }));
    expect(themeApi.save.mock.lastCall[0].themes.tet).toEqual({ auto: false, from: -7, to: 6 });
});

it('names the two themes whose days overlap, and keeps what was picked', async () => {
    themeApi.save.mockRejectedValue({ response: { data: { error: 'tet and noel would both show on 24/12/2027' } } });
    await show();
    fireEvent.change(card('noel').getByLabelText('from: day'), { target: { value: '10' } });
    await press(card('noel').getByRole('button', { name: 'saveDays' }));
    expect(toast.error).toHaveBeenCalledWith('overlap names.tet names.noel 24/12/2027');
    expect(card('noel').getByLabelText('from: day')).toHaveValue('10');
});
