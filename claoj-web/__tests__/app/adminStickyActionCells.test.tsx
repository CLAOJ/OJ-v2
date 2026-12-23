import { createElement } from 'react';
import { readFileSync } from 'fs';
import path from 'path';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import AdminSubmissionPage from '@/app/[locale]/admin/submissions/page';
import { adminSubmissionApi } from '@/lib/adminApi';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (p: string): string | undefined => {
        let node: any = messages;
        for (const k of p.split('.')) node = node?.[k];
        return typeof node === 'string' ? node : undefined;
    };
    const useTranslations = (ns?: string) => {
        const full = (key: string) => (ns ? `${ns}.${key}` : key);
        const t = (key: string, values?: Record<string, string | number>) => {
            const s = get(full(key)) ?? full(key);
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        t.rich = (key: string, values?: Record<string, unknown>) => {
            const s = (get(full(key)) ?? full(key)).replace(/<\w+>(.*?)<\/\w+>/g, '$1');
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('next/navigation', () => ({
    useParams: () => ({}),
    usePathname: () => '/admin/submissions',
    useSearchParams: () => new URLSearchParams(''),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn() },
    apiErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminApi', () => ({
    adminSubmissionApi: {
        list: jest.fn(),
        rejudge: jest.fn(),
        rescore: jest.fn(),
        abort: jest.fn(),
        delete: jest.fn(),
        batchRejudge: jest.fn(),
        rescoreAll: jest.fn(),
        bulkDelete: jest.fn(),
    },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));

const subApi = adminSubmissionApi as jest.Mocked<typeof adminSubmissionApi>;

const submission = {
    id: 42,
    user: 'bob',
    problem: 'aplusb',
    problem_name: 'A+B',
    language: 'PY3',
    status: 'D',
    result: 'AC',
    score: 100,
    time: 0.123,
    memory: 1024,
    date: '2026-01-01T00:00:00Z',
    is_pretested: false,
};

/** Tailwind class tokens, so "bg-card-muted" cannot match "bg-card-muted-40". */
function classes(node: Element): string[] {
    return (node.getAttribute('class') ?? '').split(/\s+/).filter(Boolean);
}

function renderSubmissions() {
    subApi.list.mockResolvedValue({ data: { data: [submission], total: 1, page: 1, page_size: 50 } } as any);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><AdminSubmissionPage /></QueryClientProvider>);
}

const PAGES = ['submissions', 'problems', 'contests', 'users'];

describe('frozen action column', () => {
    it('paints the frozen header cell with the opaque pre-mixed tint', async () => {
        renderSubmissions();

        const header = (await screen.findAllByRole('columnheader'))
            .find(th => th.textContent?.trim() === 'Actions')!;
        const tokens = classes(header);

        // `bg-muted/30` would stack on the thead's own alpha and let the header
        // labels scrolling underneath show through the frozen cell.
        expect(tokens).toContain('bg-card-muted');
        expect(tokens.filter(c => c.startsWith('bg-muted/'))).toEqual([]);
    });

    it('keeps the frozen body cell opaque and tinted like the hovered row', async () => {
        renderSubmissions();

        const row = (await screen.findByText('bob')).closest('tr')!;
        expect(classes(row)).toContain('group');

        const cell = row.lastElementChild!;
        const tokens = classes(cell);
        // Pinned from md up only: on a phone it would cover the row it acts on.
        expect(tokens).toContain('md:sticky');
        expect(tokens).not.toContain('sticky');
        // Resting: the row's own surface, opaque.
        expect(tokens).toContain('bg-card');
        // Hover: 40% muted over card, pre-mixed so it stays opaque.
        expect(tokens).toContain('group-hover:bg-card-muted-40');
        expect(tokens.filter(c => c.startsWith('bg-muted/') || c.startsWith('group-hover:bg-muted/'))).toEqual([]);
    });

    it('does the same on problems, contests and users', () => {
        for (const page of PAGES) {
            const file = path.join(process.cwd(), 'src/app/[locale]/admin', page, 'page.tsx');
            const lines = readFileSync(file, 'utf8').split('\n')
                .filter(line => line.includes('md:sticky md:right-0'));
            expect(lines.length).toBeGreaterThanOrEqual(2);

            for (const line of lines) {
                const tokens = (line.match(/className="([^"]*)"/)?.[1] ?? '').split(/\s+/).filter(Boolean);
                if (line.includes('<th')) {
                    expect(tokens.some(t => /^bg-card-muted(-\d+)?$/.test(t))).toBe(true);
                } else {
                    expect(tokens).toContain('bg-card');
                    expect(tokens.some(t => /^group-hover:bg-card-muted(-\d+)?$/.test(t))).toBe(true);
                }
                // No translucent tint on a frozen cell: it would double up with
                // the row/thead alpha underneath.
                expect(tokens.some(t => /^(group-hover:)?bg-muted\//.test(t))).toBe(false);
            }
        }
    });

    it('defines the tints as theme tokens mixed from muted and card', () => {
        const css = readFileSync(path.join(process.cwd(), 'src/app/[locale]/globals.css'), 'utf8');
        const tokens = css.match(/^ {2}--color-card-muted(?:-\d+)?: .*$/gm) ?? [];

        // card-muted (30%), -40 and -50 cover every tint the four tables paint.
        expect(tokens).toHaveLength(3);
        for (const token of tokens) {
            // Mixed from the theme vars, so light and dark each get their own
            // shade; a hand-picked hex would only be right in one theme.
            expect(token).toContain('color-mix(');
            expect(token).toContain('hsl(var(--muted))');
            expect(token).toContain('hsl(var(--card))');
            expect(token).not.toContain('#');
        }
    });
});