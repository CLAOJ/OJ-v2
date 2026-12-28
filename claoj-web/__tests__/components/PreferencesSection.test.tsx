import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { NextIntlClientProvider } from 'next-intl';
import { PreferencesSection } from '@/components/settings/PreferencesSection';
import api from '@/lib/api';
import { timezones } from '@/lib/profileChoices';

const setSiteTheme = jest.fn();
let siteTheme: string | undefined;
jest.mock('next-themes', () => ({ useTheme: () => ({ theme: siteTheme, setTheme: setSiteTheme }) }));
const refresh = jest.fn();
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ refresh }) }));
const setEditorTheme = jest.fn();
jest.mock('@/hooks/useEditorTheme', () => ({
    useEditorTheme: () => ({ theme: 'auto', dark: true, setTheme: setEditorTheme }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), patch: jest.fn() } }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

// What /user/me returns; it still carries the old account theme fields, which
// the form must ignore and never send back.
const saved = { timezone: 'Asia/Ho_Chi_Minh', language_id: 1, ace_theme: 'monokai', site_theme: 'light', vietnamese_occasions: false };
const otherZone = timezones().find(z => z !== saved.timezone)!;

function renderSection() {
    render(
        <NextIntlClientProvider locale="en" messages={{}} onError={() => {}} getMessageFallback={({ key }) => key}>
            <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
                <PreferencesSection />
            </QueryClientProvider>
        </NextIntlClientProvider>
    );
}

async function field(id: string) {
    return waitFor(() => {
        const el = document.getElementById(id);
        if (!el) throw new Error(`${id} not rendered yet`);
        return el as HTMLSelectElement;
    });
}

const saveButton = () => screen.getByRole('button', { name: 'save' });

describe('PreferencesSection', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        siteTheme = undefined;
        (api.get as jest.Mock).mockImplementation(async (url: string) =>
            url === '/user/me' ? { data: { profile: saved } } : { data: { data: [{ id: 1, name: 'C++17' }] } });
        (api.patch as jest.Mock).mockResolvedValue({ data: {} });
    });

    it('saves only the changed timezone, never a theme', async () => {
        renderSection();
        fireEvent.change(await field('pref-timezone'), { target: { value: otherZone } });
        fireEvent.click(saveButton());
        await waitFor(() => expect(jest.requireMock('sonner').toast.success).toHaveBeenCalled());
        expect(api.patch).toHaveBeenCalledWith('/user/me', { timezone: otherZone });
        expect(refresh).not.toHaveBeenCalled();
        expect(setSiteTheme).not.toHaveBeenCalled();
        expect(setEditorTheme).not.toHaveBeenCalled();
    });

    it('saves the Vietnamese occasions and reads the account again', async () => {
        renderSection();
        const box = await screen.findByRole('checkbox', { name: 'vietnameseOccasions' });
        expect(box).not.toBeChecked();
        fireEvent.click(box);
        fireEvent.click(saveButton());
        await waitFor(() => expect(refresh).toHaveBeenCalledTimes(1));
        expect(api.patch).toHaveBeenCalledWith('/user/me', { vietnamese_occasions: true });
    });

    it('keeps the choice when saving fails, so it can be saved again', async () => {
        (api.patch as jest.Mock).mockRejectedValue(new Error('offline'));
        renderSection();
        fireEvent.click(await screen.findByRole('checkbox', { name: 'vietnameseOccasions' }));
        fireEvent.click(saveButton());
        await waitFor(() => expect(jest.requireMock('sonner').toast.error).toHaveBeenCalled());
        expect(screen.getByRole('checkbox', { name: 'vietnameseOccasions' })).toBeChecked();
        expect(saveButton()).toBeEnabled();
        expect(refresh).not.toHaveBeenCalled();
    });

    it('shows the browser theme, not the account one, and follows the system when unset', async () => {
        renderSection();
        expect(await field('pref-site-theme')).toHaveValue('system');
        expect(await field('pref-ace-theme')).toHaveValue('auto');
    });

    it('shows the theme picked with the navbar button', async () => {
        siteTheme = 'dark';
        renderSection();
        expect(await field('pref-site-theme')).toHaveValue('dark');
    });

    it('switches the site theme in this browser at once, without saving', async () => {
        renderSection();
        fireEvent.change(await field('pref-site-theme'), { target: { value: 'dark' } });
        expect(setSiteTheme).toHaveBeenCalledWith('dark');
        expect(saveButton()).toBeDisabled();
        expect(api.patch).not.toHaveBeenCalled();
    });

    it('switches the editor theme in this browser at once, without saving', async () => {
        renderSection();
        fireEvent.change(await field('pref-ace-theme'), { target: { value: 'github' } });
        expect(setEditorTheme).toHaveBeenCalledWith('github');
        expect(saveButton()).toBeDisabled();
        expect(api.patch).not.toHaveBeenCalled();
    });
});
