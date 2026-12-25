import { createElement } from 'react';
import { render, screen, fireEvent, within, waitFor, act } from '@testing-library/react';
import MiscConfigsPage from '@/app/[locale]/admin/misc-configs/page';
import LanguagesPage from '@/app/[locale]/admin/languages/page';
import { adminLanguageApi, adminMiscConfigApi } from '@/lib/adminApi';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string): string | undefined => {
        let node: any = messages;
        for (const k of path.split('.')) node = node?.[k];
        return typeof node === 'string' ? node : undefined;
    };
    const useTranslations = (ns?: string) => {
        const full = (key: string) => (ns ? `${ns}.${key}` : key);
        const t = (key: string, values?: Record<string, string | number>) => {
            const s = get(full(key)) ?? key;
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: { is_superuser: true, is_staff: true, permissions: [] } }),
}));
jest.mock('@/lib/adminApi', () => ({
    adminMiscConfigApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
    adminLanguageApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const miscApi = adminMiscConfigApi as jest.Mocked<typeof adminMiscConfigApi>;
const languageApi = adminLanguageApi as jest.Mocked<typeof adminLanguageApi>;

const config = { id: 1, key: 'site_name', value: 'CLAOJ' };

const language = {
    id: 5,
    key: 'python',
    name: 'Python',
    short_name: 'PY',
    common_name: 'Python 3',
    ace: 'python',
    pygments: 'python',
    extension: 'py',
    file_only: false,
    file_size_limit: 0,
    include_in_problem: true,
    info: '',
    template: '',
    description: '',
};

beforeEach(() => {
    jest.clearAllMocks();
    miscApi.list.mockResolvedValue({ data: { data: [config], total: 1 } } as any);
    miscApi.detail.mockResolvedValue({ data: config } as any);
    miscApi.update.mockResolvedValue({ data: {} } as any);
    miscApi.create.mockResolvedValue({ data: {} } as any);
    languageApi.list.mockResolvedValue({ data: { data: [language], total: 1 } } as any);
    languageApi.detail.mockResolvedValue({ data: language } as any);
    languageApi.update.mockResolvedValue({ data: {} } as any);
    languageApi.create.mockResolvedValue({ data: {} } as any);
});

async function settle() {
    await new Promise(resolve => setTimeout(resolve, 350));
}

/** The Edit button of the only row in the table. */
async function clickRowEdit(rowText: string) {
    const row = (await screen.findAllByText(rowText))[0].closest('tr');
    expect(row).not.toBeNull();
    fireEvent.click(within(row as HTMLElement).getAllByRole('button')[0]);
}

describe('admin create dialogs do not inherit an edit target', () => {
    it('misc configs: Add after a successful edit opens a create form', async () => {
        render(createElement(MiscConfigsPage));

        await clickRowEdit('site_name');
        expect(await screen.findByText('Edit Config')).toBeInTheDocument();
        expect(screen.getByLabelText('Key')).toHaveValue('site_name');
        fireEvent.change(screen.getByLabelText('Key'), { target: { value: 'site_title' } });

        fireEvent.click(screen.getByRole('button', { name: 'Save Changes' }));
        await waitFor(() => expect(miscApi.update).toHaveBeenCalledWith(1, { key: 'site_title', value: 'CLAOJ' }));
        await waitFor(() => expect(screen.queryByText('Edit Config')).not.toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: /Add Config/ }));

        expect(await screen.findByText('Create Config')).toBeInTheDocument();
        const keyInput = screen.getByLabelText('Key');
        expect(keyInput).toBeEnabled();
        expect(keyInput).toHaveValue('');
    });

    it('misc configs: Add after cancelling an edit opens a create form', async () => {
        render(createElement(MiscConfigsPage));

        await clickRowEdit('site_name');
        expect(await screen.findByText('Edit Config')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));

        fireEvent.click(screen.getByRole('button', { name: /Add Config/ }));
        expect(await screen.findByText('Create Config')).toBeInTheDocument();
        expect(screen.getByLabelText('Key')).toBeEnabled();
    });

    it('languages: Add after cancelling an edit clears the key field', async () => {
        render(createElement(LanguagesPage));

        await clickRowEdit('python');
        expect(await screen.findByText('Edit Language')).toBeInTheDocument();
        expect(screen.getByLabelText('Language Key')).toHaveValue('python');

        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
        await waitFor(() => expect(screen.queryByText('Edit Language')).not.toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: /Add Language/ }));
        expect(await screen.findByText('Create Language')).toBeInTheDocument();
        const keyInput = screen.getByLabelText('Language Key');
        expect(keyInput).toBeEnabled();
        expect(keyInput).toHaveValue('');
    });

    it('languages: Add after a successful save becomes a create form', async () => {
        render(createElement(LanguagesPage));

        await clickRowEdit('python');
        expect(await screen.findByText('Edit Language')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'Save Changes' }));
        await waitFor(() => expect(languageApi.update).toHaveBeenCalled());
        await waitFor(() => expect(screen.queryByText('Edit Language')).not.toBeInTheDocument());

        fireEvent.click(screen.getByRole('button', { name: /Add Language/ }));
        expect(await screen.findByText('Create Language')).toBeInTheDocument();
        expect(screen.getByLabelText('Language Key')).toBeEnabled();
    });
});

describe('misc config search', () => {
    it('searches from page 1 instead of the page the admin was on', async () => {
        miscApi.list.mockResolvedValue({ data: { data: [config], total: 60 } } as any);
        render(createElement(MiscConfigsPage));

        await waitFor(() => expect(miscApi.list).toHaveBeenCalledWith(1, 50, undefined));
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await waitFor(() => expect(miscApi.list).toHaveBeenLastCalledWith(2, 50, undefined));

        fireEvent.change(screen.getByPlaceholderText('Search configs by key...'), { target: { value: 'site' } });
        await act(async () => { await settle(); });

        expect(miscApi.list).toHaveBeenLastCalledWith(1, 50, 'site');
        expect(miscApi.list).not.toHaveBeenCalledWith(2, 50, 'site');
    });
});
