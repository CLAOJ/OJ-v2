import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemDiffMatrixPage from '@/app/[locale]/admin/problems/[code]/diff/page';
import { adminProblemApi } from '@/lib/adminApi';
import type { AdminProblemDiffResponse } from '@/types';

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
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('next/navigation', () => ({
    useParams: () => ({ code: 'ABC' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/lib/adminApi', () => ({
    adminProblemApi: { diff: jest.fn() },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));

const problemApi = adminProblemApi as jest.Mocked<typeof adminProblemApi>;

const data: AdminProblemDiffResponse = {
    problem: 'ABC',
    problem_name: 'ABC Problem',
    submissions: [
        {
            id: 1,
            user: 'alice',
            date: '2025-01-01T00:00:00Z',
            language: 'PY3',
            status: 'D',
            result: 'AC',
            points: 100,
            time: 0.1,
            cases: [{ case: 1, status: 'AC', points: 100, total: 100 }],
        },
        {
            id: 2,
            user: 'bob',
            date: '2025-01-02T00:00:00Z',
            language: 'PY3',
            status: 'D',
            result: 'WA',
            points: 0,
            time: 0.2,
            cases: [{ case: 1, status: 'WA', points: 0, total: 100 }],
        },
    ],
};

function renderPage() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <ProblemDiffMatrixPage />
        </QueryClientProvider>
    );
}

describe('problem diff matrix (phones)', () => {
    beforeEach(() => {
        problemApi.diff.mockResolvedValue({ data } as never);
    });

    it('names the user filter after its placeholder', async () => {
        renderPage();

        // Reuses the placeholder key, so both locales already have the text.
        expect(await screen.findByLabelText('Filter by username')).toBeInTheDocument();
        expect(problemApi.diff).toHaveBeenCalledWith('ABC', undefined);
    });

    it('toggles a row exactly once when the whole label is tapped', async () => {
        renderPage();

        const box = await screen.findByRole('checkbox', { name: /#1/ });
        expect(box).not.toBeChecked();

        // Tapping the label's padding is the added 40px target: the row's own
        // onClick must not fire a second, cancelling toggle.
        fireEvent.click(box.closest('label')!);

        await waitFor(() => expect(box).toBeChecked());

        // A second tap on the padding deselects again, still one toggle per tap.
        fireEvent.click(box.closest('label')!);
        await waitFor(() => expect(box).not.toBeChecked());
    });

    it('names the verdicts and statuses instead of showing the judge codes', async () => {
        problemApi.diff.mockResolvedValue({
            data: {
                ...data,
                submissions: [
                    ...data.submissions,
                    // A submission with no result yet shows its status, translated.
                    {
                        id: 3,
                        user: 'carol',
                        date: '2025-01-03T00:00:00Z',
                        language: 'PY3',
                        status: 'QU',
                        result: null,
                        points: null,
                        time: null,
                        cases: [],
                    },
                ],
            },
        } as never);
        renderPage();

        // Row results read as verdict names.
        expect(await screen.findByText('Accepted')).toBeInTheDocument();
        expect(screen.getByText('Wrong Answer')).toBeInTheDocument();
        expect(screen.getByText('Queued')).toBeInTheDocument();
        // Case cells stay short (AC) but carry the readable name as their title.
        const titled = screen.getAllByTitle('Accepted');
        expect(titled.some(el => el.textContent === 'AC')).toBe(true);
    });

    it('keeps the row itself clickable', async () => {
        renderPage();

        const box = await screen.findByRole('checkbox', { name: /#2/ });
        const row = box.closest('tr')!;

        fireEvent.click(row);

        await waitFor(() => expect(box).toBeChecked());
    });
});
