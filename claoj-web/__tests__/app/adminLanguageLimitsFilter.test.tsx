import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import LanguageLimitsPage from '@/app/[locale]/admin/language-limits/page';
import { adminLanguageApi, adminLanguageLimitApi, adminProblemApi } from '@/lib/adminApi';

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
jest.mock('@/lib/adminApi', () => ({
    adminProblemApi: { list: jest.fn(), detail: jest.fn() },
    adminLanguageApi: { list: jest.fn() },
    adminLanguageLimitApi: { list: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const problemApi = adminProblemApi as unknown as {
    list: jest.Mock;
    detail: jest.Mock;
};
const languageApi = adminLanguageApi as unknown as { list: jest.Mock };
const limitApi = adminLanguageLimitApi as unknown as { list: jest.Mock };

const problems = [
    { id: 1, code: 'abc', name: 'Abc' },
    { id: 2, code: 'def', name: 'Def' },
];

function setDeepLink(code: string | null) {
    const search = code ? `?problem=${encodeURIComponent(code)}` : '';
    window.history.replaceState(null, '', `/admin/language-limits${search}`);
}

beforeEach(() => {
    jest.clearAllMocks();
    setDeepLink(null);
    problemApi.list.mockResolvedValue({ data: { data: problems, total: problems.length } } as any);
    problemApi.detail.mockResolvedValue({ data: { id: 9, code: 'deep', name: 'Deep Problem' } } as any);
    languageApi.list.mockResolvedValue({ data: { data: [], total: 0 } } as any);
    // Two pages, so "Next" is offered.
    limitApi.list.mockResolvedValue({ data: { data: [], total: 40 } } as any);
});

afterEach(() => setDeepLink(null));

describe('language limits problem filter', () => {
    it('jumps back to page 1 when the problem filter changes', async () => {
        render(<LanguageLimitsPage />);

        await waitFor(() => expect(limitApi.list).toHaveBeenCalledWith(1, 20, undefined));
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await waitFor(() => expect(limitApi.list).toHaveBeenLastCalledWith(2, 20, undefined));

        fireEvent.change(screen.getByRole('combobox'), { target: { value: 'abc' } });

        // The known code resolves from the loaded page of problems...
        await waitFor(() => expect(limitApi.list).toHaveBeenLastCalledWith(1, 20, 1));
        // ...and no request goes out with the old page and the new filter.
        expect(limitApi.list).not.toHaveBeenCalledWith(2, 20, 1);
    });

    it('resolves a deep-linked code the problem page does not contain', async () => {
        setDeepLink('deep');
        render(<LanguageLimitsPage />);

        await waitFor(() => expect(problemApi.detail).toHaveBeenCalledWith('deep'));
        await waitFor(() => expect(limitApi.list).toHaveBeenLastCalledWith(1, 20, 9));
        // An unresolved code must never turn into "all problems".
        expect(limitApi.list).not.toHaveBeenCalledWith(2, 20, undefined);
    });

    it('shows an error and keeps the filter instead of listing all problems', async () => {
        problemApi.detail.mockRejectedValueOnce(new Error('lookup failed'));
        setDeepLink('ghost');
        render(<LanguageLimitsPage />);

        expect(await screen.findByText(/Could not find problem ghost/)).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument();
        // No limits request at all: neither for "all problems" nor for a guess.
        expect(limitApi.list).not.toHaveBeenCalled();
        expect(screen.queryByText('No language limits found')).not.toBeInTheDocument();
    });

    it('retries the lookup and then lists that problem', async () => {
        problemApi.detail.mockRejectedValueOnce(new Error('lookup failed'));
        setDeepLink('deep');
        render(<LanguageLimitsPage />);

        fireEvent.click(await screen.findByRole('button', { name: 'Retry' }));

        await waitFor(() => expect(limitApi.list).toHaveBeenLastCalledWith(1, 20, 9));
        expect(screen.queryByRole('button', { name: 'Retry' })).not.toBeInTheDocument();
    });
});

describe('limits out of range', () => {
    it('are explained at their fields, while an old one that is not touched is saved', async () => {
        const update = adminLanguageLimitApi.update as jest.Mock;
        update.mockResolvedValue({ data: {} });
        limitApi.list.mockResolvedValue({ data: { data: [{ id: 5, problem_id: 1, language_id: 1, time_limit: 90, memory_limit: 64000 }], total: 1 } });
        render(<LanguageLimitsPage />);
        fireEvent.click(await screen.findByRole('button', { name: 'Edit' }));
        const time = document.getElementById('edit_time_limit') as HTMLInputElement;
        const memory = document.getElementById('edit_memory_limit') as HTMLInputElement;
        expect([time.value, memory.value]).toEqual(['90', '62.5']);

        fireEvent.change(memory, { target: { value: '0.5' } });
        fireEvent.click(screen.getByRole('button', { name: 'Save Changes' }));
        expect(screen.getAllByRole('alert')).toHaveLength(1);
        expect(memory).toHaveAttribute('aria-invalid', 'true');
        expect(update).not.toHaveBeenCalled();

        fireEvent.change(memory, { target: { value: '62.5' } });
        fireEvent.click(screen.getByRole('button', { name: 'Save Changes' }));
        await waitFor(() => expect(update).toHaveBeenCalledWith(5, { time_limit: 90, memory_limit: 64000 }));
    });
});
