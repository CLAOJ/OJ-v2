import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemForm from '@/components/admin/ProblemForm';

// Resolve keys from the real catalog, so the test reads the words the admin sees.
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

// The form's sections are exercised by their own tests; only the submit row matters here.
jest.mock('@/components/admin/problem-form/BasicInfoSection', () => ({ BasicInfoSection: () => null }));
jest.mock('@/components/admin/problem-form/ClassificationSection', () => ({ ClassificationSection: () => null }));
jest.mock('@/components/admin/problem-form/AuthorsSection', () => ({ AuthorsSection: () => null }));
jest.mock('@/components/admin/problem-form/PeopleSection', () => ({ PeopleSection: () => null }));
jest.mock('@/components/admin/problem-form/PublishingSection', () => ({ PublishingSection: () => null }));
jest.mock('@/components/admin/problem-form/AccessSection', () => ({ AccessSection: () => null }));
jest.mock('@/components/admin/problem-form/SettingsSection', () => ({ SettingsSection: () => null }));
jest.mock('@/lib/publicSearch', () => ({ fetchPublicLicenses: jest.fn(async () => []) }));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(async () => ({ data: { data: [] } })) },
}));

const existing = {
    code: 'aplusb',
    name: 'A+B',
    description: '',
    points: 100,
    partial: false,
    is_public: true,
    time_limit: 1,
    memory_limit: 256,
};

function renderForm(props: Partial<React.ComponentProps<typeof ProblemForm>> = {}) {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={qc}>
            <ProblemForm onSubmit={jest.fn()} {...props} />
        </QueryClientProvider>,
    );
}

describe('problem form submit button', () => {
    it('offers a create label on a new problem', async () => {
        renderForm();

        expect(await screen.findByRole('button', { name: 'Create Problem' })).toBeInTheDocument();
    });

    it('offers an update label when editing an existing problem', async () => {
        renderForm({ initialData: existing });

        expect(await screen.findByRole('button', { name: 'Update Problem' })).toBeInTheDocument();
    });

    it('shows the saving state while the request is in flight', async () => {
        renderForm({ initialData: existing, isLoading: true });

        const button = await screen.findByRole('button', { name: 'Saving...' });
        expect(button).toBeDisabled();
    });
});