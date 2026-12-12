import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemTranslationsPage from '@/app/[locale]/admin/problems/[code]/translations/page';
import { problemTranslationApi } from '@/lib/api';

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
            const s = get(full(key)) ?? full(key);
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('next/navigation', () => ({
    useParams: () => ({ code: 'ABC' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    problemTranslationApi: {
        list: jest.fn(),
        create: jest.fn(),
        update: jest.fn(),
        delete: jest.fn(),
    },
    apiErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const translationApi = problemTranslationApi as jest.Mocked<typeof problemTranslationApi>;

function renderPage() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <ProblemTranslationsPage />
        </QueryClientProvider>
    );
}

describe('problem translations form', () => {
    beforeEach(() => {
        translationApi.list.mockResolvedValue({ data: { data: [] } } as never);
    });

    it('labels every field of the create form', async () => {
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Add Translation/i }));

        // Each label points at its field (id + htmlFor), so the accessible name
        // matches the visible one instead of falling back to a placeholder.
        const language = await screen.findByLabelText('Language');
        const name = screen.getByLabelText('Translated name');
        const description = screen.getByLabelText('Translated statement');

        expect(language.tagName).toBe('SELECT');
        expect(name.tagName).toBe('INPUT');
        expect(description.tagName).toBe('TEXTAREA');
        expect(name).toHaveAttribute('id', 'translation-name');
        expect(description).toHaveAttribute('id', 'translation-description');
        expect(language).toHaveAttribute('id', 'translation-language');
    });

    it('keeps the fields writable through their labels', async () => {
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Add Translation/i }));

        const name = await screen.findByLabelText('Translated name');
        fireEvent.change(name, { target: { value: 'Bản dịch' } });

        await waitFor(() => expect(name).toHaveValue('Bản dịch'));
    });
});
