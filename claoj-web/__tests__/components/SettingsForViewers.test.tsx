import { act, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ConfigsPage from '@/app/[locale]/admin/misc-configs/page';
import ContributionPage from '@/app/[locale]/admin/contribution-values/page';
import FreezesPage from '@/app/[locale]/admin/streak-freezes/page';
import ThemePage from '@/app/[locale]/admin/site-theme/page';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key, useLocale: () => 'en' }));
let mockPerms: string[] = [];
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { permissions: mockPerms } }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/hooks/useDebounce', () => ({ useDebounce: (v: unknown) => v }));
jest.mock('@/lib/adminSearch', () => ({}));
jest.mock('@/app/[locale]/admin/site-theme/ThemePreview', () => ({ ThemePreview: () => null }));
const mockValues = new Proxy({}, { get: () => 5 });
const mockGreetings = new Proxy({}, { get: () => ({ vi: 'a', en: 'b' }) });
const mockTheme = {
    mode: 'schedule', theme: 'default', active: 'default', today: '2026-12-31', english: [], suggested: [{ theme: 'noel', start: '2026-12-20', end: '2026-12-26' }],
    greetings: mockGreetings, default_greetings: mockGreetings, greeting_max: 40,
    schedule: [{ theme: 'noel', start: '2026-12-20', end: '2026-12-26', yearly: true, from: '', until: '' }],
};
jest.mock('@/lib/adminApi', () => ({
    adminSiteThemeApi: { get: async () => ({ data: mockTheme }) },
    adminContributionApi: { get: async () => ({ data: { values: mockValues, defaults: mockValues } }) },
    adminStreakFreezeApi: { list: async () => ({ data: { data: [{ id: 1, day: '2026-12-31', quantity: 1, reason: 'one', created_at: '2026-12-31' }] } }) },
    adminMiscConfigApi: { list: async () => ({ data: { data: [{ id: 1, key: 'one', value: '1' }], total: 1 } }) },
}));

const pages = [
    ['themes', <ThemePage key="t" />, 'englishTitle'], ['contribution', <ContributionPage key="c" />, 'problems'],
    ['freezes', <FreezesPage key="f" />, 'one'], ['settings', <ConfigsPage key="s" />, 'one'],
] as const;
const usable = () => [...document.querySelectorAll<HTMLElement>('button, input:not([aria-label="miscConfigs.searchPlaceholder"]), select')]
    .filter(e => !e.matches(':disabled') && !/page/i.test(e.textContent ?? ''));

it.each(pages)('%s: who may only view changes nothing, who may change can', async (_n, page, text) => {
    const show = async () => {
        let unmount = () => {};
        await act(async () => { ({ unmount } = render(<QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>)); });
        expect((await screen.findAllByText(text)).length).toBeGreaterThan(0);
        return unmount;
    };
    mockPerms = ['judge.view_miscconfig'];
    const unmount = await show();
    expect(usable()).toEqual([]);
    unmount();
    mockPerms = ['judge.add_miscconfig', 'judge.change_miscconfig', 'judge.delete_miscconfig'];
    await show();
    expect(usable().length).toBeGreaterThan(1);
});
