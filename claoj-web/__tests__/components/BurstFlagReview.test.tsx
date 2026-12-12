import { createElement } from 'react';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import BurstFlagAdminPage from '@/app/[locale]/admin/burst-flags/[id]/page';
import { adminBurstApi } from '@/lib/adminApi';

// Resolve keys from the real en.json, so the tests check the words the admin sees.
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

jest.mock('@/navigation', () => {
    return { Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) };
});

jest.mock('next/navigation', () => ({ useParams: () => ({ id: '7' }) }));

jest.mock('@/lib/adminApi', () => ({
    adminBurstApi: { detail: jest.fn(), decide: jest.fn(), archive: jest.fn(), referenceCheck: jest.fn() },
    adminErrorMessage: (_e: unknown, fallback: string) => fallback,
}));

jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/components/admin/UserEditorModal', () => ({ RestrictionsSection: () => null }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

// Shaped like the BurstFlagDetail the API returns (admin_burst.go).
function flag(overrides: Record<string, unknown>) {
    return {
        id: 7,
        user_id: 42,
        username: 'mira_test',
        status: 'open',
        window_start: '2026-11-20T10:00:00Z',
        window_end: '2026-11-20T12:00:00Z',
        score: 4.2,
        signals: {
            problems: 6,
            lifetime_share: 0.9,
            hardness_jump: true,
            fingerprint_share: 0.8,
            cascade_indent: 1,
            blank_templates: 0,
        },
        decision_note: '',
        decided_by: null,
        decided_at: null,
        reference_status: 'done',
        reference_report: null,
        created_at: '2026-11-20T12:05:00Z',
        submissions: [
            { id: 501, problem_id: 3, problem: 'A', problem_name: 'Two Sum', time: '2026-11-20T10:05:00Z', verdict: 'AC', language: 'PY3', source: '' },
            { id: 502, problem_id: 4, problem: 'B', problem_name: 'Merge Lists', time: '2026-11-20T10:40:00Z', verdict: 'AC', language: 'PY3', source: '' },
        ],
        restrictions: [],
        reference_plan: [
            { problem_id: 3, problem: 'A', name: 'Two Sum', language: 'PY3', cached: true },
            { problem_id: 4, problem: 'B', name: 'Merge Lists', language: 'PY3', cached: false },
        ],
        llm_calls: 0,
        ...overrides,
    };
}

function renderPage(f: ReturnType<typeof flag>) {
    (adminBurstApi.detail as jest.Mock).mockResolvedValue({ data: f });
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <BurstFlagAdminPage />
        </QueryClientProvider>
    );
}

beforeEach(() => {
    jest.clearAllMocks();
});

describe('burst flag review panel', () => {
    it('shows the verdict, summary, evidence and the per-submission marks', async () => {
        renderPage(flag({
            reference_report: {
                review: {
                    verdict: 'likely_cheat',
                    summary: 'Both solutions share one template.',
                    evidence: [{ kind: 'copy', text: 'Same variable names in A and B', submissions: [501, 502] }],
                    problems: [
                        { submission: 501, verdict: 'not_own' },
                        { submission: 502, verdict: 'own' },
                    ],
                },
                references: [{ problem: 'A', language: 'PY3', generated: 2, admin: 0, note: '' }],
                chunks: 1,
            },
        }));

        expect(await screen.findByText('Likely cheating')).toBeInTheDocument();
        expect(screen.getByText('Both solutions share one template.')).toBeInTheDocument();
        expect(screen.getByText('Same variable names in A and B')).toBeInTheDocument();
        expect(screen.getByText('Copy')).toBeInTheDocument();
        expect(screen.getByText('Not own')).toBeInTheDocument();
        expect(screen.getByText('Own')).toBeInTheDocument();
        expect(screen.queryByText('Run the review again to see results.')).not.toBeInTheDocument();
    });

    it('shows the error and the review note for a failed run that has a partial review', async () => {
        renderPage(flag({
            reference_status: 'failed',
            reference_report: {
                review: {
                    verdict: 'suspicious',
                    summary: 'Only one chunk could be read.',
                    evidence: [],
                    note: 'partial: 1 of 2 chunks failed',
                },
                chunks: 2,
                error: 'upstream timeout',
            },
        }));

        expect(await screen.findByText('upstream timeout')).toBeInTheDocument();
        expect(screen.getByText('Partial review: 1 of 2 chunks failed')).toBeInTheDocument();
        expect(screen.getByText('Only one chunk could be read.')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Review again' })).toBeEnabled();
    });

    it('shows the enqueue error, not the legacy notice, when only {error} is stored', async () => {
        renderPage(flag({
            reference_status: 'failed',
            reference_report: { error: 'queue unavailable' },
        }));

        expect(await screen.findByText('queue unavailable')).toBeInTheDocument();
        expect(screen.queryByText('Run the review again to see results.')).not.toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Review again' })).toBeInTheDocument();
    });

    it('shows the legacy notice for an old array report', async () => {
        renderPage(flag({
            reference_status: 'done',
            reference_report: [{ username: 'mira_test', verdict: 'copied' }],
        }));

        expect(await screen.findByText('Run the review again to see results.')).toBeInTheDocument();
        expect(screen.queryByText('Likely cheating')).not.toBeInTheDocument();
    });

    it('names each submission verdict instead of showing the judge code', async () => {
        renderPage(flag({}));

        // Both submissions are AC: the column reads "Accepted", not the enum.
        expect(await screen.findAllByText('Accepted')).toHaveLength(2);
        expect(screen.queryByText('AC')).not.toBeInTheDocument();
    });

    it('shows the running state while the review is in progress', async () => {
        renderPage(flag({ reference_status: 'running', reference_report: null }));

        const button = await screen.findByRole('button', { name: 'Reviewing…' });
        expect(button).toBeDisabled();
        expect(screen.queryByText('Run the review again to see results.')).not.toBeInTheDocument();
    });
});
