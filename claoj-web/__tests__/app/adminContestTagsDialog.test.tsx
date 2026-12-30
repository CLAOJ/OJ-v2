import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import AdminContestTagsPage from '@/app/[locale]/admin/contests/tags/page';
import api from '@/lib/api';

jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { is_superuser: true } }) }));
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
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
// jsdom never finishes the exit animation, so the dialog would stay in the tree.
jest.mock('framer-motion', () => {
    const ANIMATION_PROPS = new Set(['initial', 'animate', 'exit', 'transition', 'variants', 'whileHover', 'whileTap']);
    const htmlProps = (props: Record<string, unknown>) =>
        Object.fromEntries(Object.entries(props).filter(([key]) => !ANIMATION_PROPS.has(key)));
    return {
        motion: {
            div: ({ children, ...props }: any) => createElement('div', htmlProps(props), children),
        },
        AnimatePresence: ({ children }: any) => children,
        useReducedMotion: () => false,
    };
});
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), delete: jest.fn() },
    apiErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminSearch', () => ({ searchContests: jest.fn(async () => []) }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const apiGet = api.get as jest.Mock;

const tag = {
    id: 3,
    name: 'icpc',
    color: '#3b82f6',
    description: 'ICPC rounds',
    contest_count: 2,
    contest_ids: [],
    contests: [],
};

function renderPage() {
    apiGet.mockImplementation(async (url: string) => {
        if (url.startsWith('/admin/contest-tags?')) {
            return { data: { data: [tag], total: 1, page: 1, page_size: 100 } };
        }
        return { data: { ...tag, contest_ids: [11], contests: [{ id: 11, key: 'icpc-2026', name: 'ICPC 2026' }] } };
    });
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><AdminContestTagsPage /></QueryClientProvider>);
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    window.alert = jest.fn();
});

describe('contest tag modal is a real dialog', () => {    it('opens the create form as a named dialog and closes on Escape', async () => {
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: 'Create Tag' }));

        // The heading names the dialog, so the role query alone proves it.
        await screen.findByRole('dialog', { name: 'Create Tag' });
        // The fields are still the same ones the form always had.
        expect(screen.getByLabelText(/Tag Name/)).toHaveValue('');

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    });

    it('opens the edit form as a named dialog seeded from the detail endpoint', async () => {
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: 'Edit tag' }));

        await screen.findByRole('dialog', { name: 'Edit Tag' });
        expect(screen.getByLabelText(/Tag Name/)).toHaveValue('icpc');
        expect(apiGet).toHaveBeenCalledWith('/admin/contest-tag/3');

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    });

    it('asks before discarding a typed name when Escape closes the edit form', async () => {
        // "Keep editing": the draft must survive the Escape.
        mockConfirm.mockResolvedValue(false);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: 'Edit tag' }));
        const name = await screen.findByLabelText(/Tag Name/);
        await waitFor(() => expect(name).toHaveValue('icpc'));
        fireEvent.change(name, { target: { value: 'icpc-open' } });

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(screen.getByRole('dialog', { name: 'Edit Tag' })).toBeInTheDocument();
        expect(screen.getByLabelText(/Tag Name/)).toHaveValue('icpc-open');
    });
});