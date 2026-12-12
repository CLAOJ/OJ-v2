import { createElement } from 'react';
import { render, screen, within, fireEvent } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import AiTab from '@/app/[locale]/admin/plagiarism/AiTab';
import { adminMossApi, adminContestApi } from '@/lib/adminApi';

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

jest.mock('@/lib/adminApi', () => ({
    adminMossApi: {
        aiReport: jest.fn(),
        references: jest.fn(),
        addReference: jest.fn(),
        deleteReference: jest.fn(),
        regenerate: jest.fn(),
    },
    adminContestApi: { detail: jest.fn() },
    adminErrorMessage: (_e: unknown, fallback: string) => fallback,
}));

jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));

const CONTEST = 'sample-contest';

// Shaped like jobs.AIReport (ai.json): rows are AIReviewRow with the Review fields flat.
const report = {
    generated_at: '2026-12-01T09:00:00Z',
    model: 'sample-model',
    problems: [],
    rows: [
        {
            username: 'nova_ko',
            verdict: 'likely_cheat',
            summary: 'Solutions track an AI reference closely.',
            note: 'partial: 1 of 3 chunks failed; bad reply',
            evidence: [
                { kind: 'ai', text: 'Matches the generated reference on A', submissions: [9001] },
                { kind: 'copy', text: 'Same identifiers as an earlier entry', submissions: [8842] },
            ],
            problems: [{ submission: 9001, verdict: 'not_own' }],
            facts: { rewrites: 2, above_history: true, prev_max_points: 40, rating_before: 1520, speed_inversion: true },
            matches: [
                { submission_id: 9001, other_user: 'quill_tm', other_submission_id: 8842, pct: 93, earlier: true, ai_ref: false },
                { submission_id: 9002, other_user: 'ai_reference', other_submission_id: 0, pct: 88, earlier: false, ai_ref: true },
            ],
        },
        {
            username: 'lumen_dev',
            verdict: 'suspicious',
            summary: 'Fast solve on a hard problem.',
            evidence: null,
            facts: { rewrites: 0, above_history: null, prev_max_points: null, rating_before: null, speed_inversion: false },
            matches: null,
        },
        {
            username: 'birch_01',
            verdict: 'clean',
            summary: 'Nothing unusual.',
            evidence: [],
            facts: { rewrites: 0, above_history: null, prev_max_points: null, rating_before: null, speed_inversion: false },
            matches: [],
        },
    ],
};

function renderTab() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <AiTab contestKey={CONTEST} languages={['PY3']} problems={['A']} />
        </QueryClientProvider>
    );
}

function rowOf(username: string) {
    return screen.getByText(username).closest('tr') as HTMLElement;
}

beforeEach(() => {
    jest.clearAllMocks();
    (adminMossApi.references as jest.Mock).mockResolvedValue({ data: { references: [] } });
    (adminContestApi.detail as jest.Mock).mockResolvedValue({ data: { problems: [] } });
});

describe('AiTab with a review-format ai.json', () => {
    beforeEach(() => {
        (adminMossApi.aiReport as jest.Mock).mockResolvedValue({ data: report });
    });

    it('hides clean rows by default', async () => {
        renderTab();
        expect(await screen.findByText('nova_ko')).toBeInTheDocument();
        expect(screen.getByText('lumen_dev')).toBeInTheDocument();
        expect(screen.queryByText('birch_01')).not.toBeInTheDocument();
        expect(screen.getByRole('button', { name: /^Clean/ })).toHaveAttribute('aria-pressed', 'false');
    });

    it('shows clean rows after the clean chip is clicked', async () => {
        renderTab();
        await screen.findByText('nova_ko');
        fireEvent.click(screen.getByRole('button', { name: /^Clean/ }));
        expect(screen.getByText('birch_01')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: /^Clean/ })).toHaveAttribute('aria-pressed', 'true');
    });

    it('expands a row to show its evidence, facts and matches', async () => {
        const { container } = renderTab();
        await screen.findByText('nova_ko');
        fireEvent.click(within(rowOf('nova_ko')).getByRole('button', { name: 'Show details' }));

        // Evidence, with the kind tag and the cited submission link.
        expect(screen.getByText('Matches the generated reference on A')).toBeInTheDocument();
        expect(screen.getByText('AI')).toBeInTheDocument();
        const evidenceItem = screen.getByText('Matches the generated reference on A').closest('li') as HTMLElement;
        expect(within(evidenceItem).getByRole('link', { name: '#9001' })).toHaveAttribute('href', '/admin/submissions/9001');

        // Facts.
        expect(screen.getByRole('link', { name: '2 submissions' })).toHaveAttribute(
            'href',
            `/submissions?user=nova_ko&contest=${CONTEST}`
        );
        expect(screen.getByText('above history (prev max 40)')).toBeInTheDocument();
        expect(screen.getByText('faster than an easier problem')).toBeInTheDocument();
        expect(screen.getByText('rating 1520')).toBeInTheDocument();

        // Earlier match links to the other submission.
        expect(screen.getByText('93%')).toBeInTheDocument();
        expect(screen.getByText('other submission is earlier')).toBeInTheDocument();
        expect(container.querySelector('a[href="/admin/submissions/8842"]')).toHaveTextContent('#8842');

        // AI-reference match is text only: no link to its other submission ID.
        expect(screen.getByText('88%')).toBeInTheDocument();
        // An AI-reference match has no earlier/later direction.
        expect(screen.queryByText('other submission is later')).not.toBeInTheDocument();
        expect(container.querySelector('a[href="/admin/submissions/0"]')).toBeNull();
        expect(screen.getByText('ai_reference')).toBeInTheDocument();
    });

    it('translates the row note and shows when and by which model the report was made', async () => {
        renderTab();
        await screen.findByText('nova_ko');
        expect(screen.getByText(/by sample-model/)).toBeInTheDocument();
        fireEvent.click(within(rowOf('nova_ko')).getByRole('button', { name: 'Show details' }));
        expect(screen.getByText('Partial review: 1 of 3 chunks failed: bad reply')).toBeInTheDocument();
    });

    it('renders null evidence and null matches without crashing', async () => {
        renderTab();
        await screen.findByText('lumen_dev');
        fireEvent.click(within(rowOf('lumen_dev')).getByRole('button', { name: 'Show details' }));
        expect(screen.getByText('No evidence cited.')).toBeInTheDocument();
        expect(screen.queryByText('Matches')).not.toBeInTheDocument();
    });
});

describe('AiTab reference origins', () => {
    it('labels a reference with its translated origin, not the raw enum', async () => {
        (adminMossApi.references as jest.Mock).mockResolvedValue({
            data: {
                references: [
                    { id: 3, problem_code: 'MOONCAKE', language: 'cpp', origin: 'generated', model: 'sample-model', source: 'int main(){}' },
                ],
            },
        });
        renderTab();

        // The badge and the viewer title read "Generated", never "generated".
        expect(await screen.findByText('Generated')).toBeInTheDocument();
        expect(screen.queryByText('generated')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: /sample-model/ }));
        expect(await screen.findByText('MOONCAKE · cpp · Generated · sample-model')).toBeInTheDocument();
    });
});

describe('AiTab with an old-format ai.json', () => {
    it('shows the old-format notice instead of the table', async () => {
        (adminMossApi.aiReport as jest.Mock).mockResolvedValue({
            data: {
                generated_at: '2026-10-01T09:00:00Z',
                model: '',
                problems: [],
                rows: [{ username: 'old_user', problem_code: 'A', ai_match: 0.91 }],
            },
        });
        renderTab();
        expect(
            await screen.findByText('This result is from an older check and cannot be shown. Run the plagiarism check again.')
        ).toBeInTheDocument();
        expect(screen.queryByText('old_user')).not.toBeInTheDocument();
        expect(screen.queryByRole('button', { name: /^Clean/ })).not.toBeInTheDocument();
    });
});
