import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import JudgesListPage from '@/app/[locale]/admin/judges/page';
import JudgeDetailPage from '@/app/[locale]/admin/judges/[id]/page';
import api from '@/lib/api';
import { adminJudgeApi } from '@/lib/adminApi';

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
jest.mock('next/navigation', () => ({
    useParams: () => ({ id: '1' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/lib/adminApi', () => ({
    adminJudgeApi: {
        block: jest.fn(),
        unblock: jest.fn(),
        enable: jest.fn(),
        disable: jest.fn(),
        delete: jest.fn(),
        detail: jest.fn(),
        update: jest.fn(),
        create: jest.fn(),
    },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminSearch', () => ({ searchContests: jest.fn(async () => []) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const judgeApi = adminJudgeApi as jest.Mocked<typeof adminJudgeApi>;
const apiGet = api.get as jest.Mock;

const judge = {
    id: 1,
    name: 'Vịt Con',
    online: false,
    is_blocked: false,
    is_disabled: false,
    last_ip: '10.0.0.2',
    ping: 12,
    load: 0,
};

const detail = {
    ...judge,
    description: 'contest judge',
    start_time: '2026-01-01T00:00:00Z',
    runtimes: [],
    normal: true,
    new_contests: false,
    contest_ids: [],
    contests: [],
};

function renderWithClient(element: React.ReactElement) {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}>{element}</QueryClientProvider>);
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    apiGet.mockResolvedValue({ data: { data: [judge], total: 1, page: 1, page_size: 20 } });
    judgeApi.detail.mockResolvedValue({ data: detail } as any);
    for (const fn of [judgeApi.block, judgeApi.unblock, judgeApi.enable, judgeApi.disable]) {
        (fn as jest.Mock).mockResolvedValue({ data: { success: true } });
    }
});

describe('admin judges list', () => {
    it('blocks only after the confirm is accepted, and the message names the judge', async () => {
        renderWithClient(<JudgesListPage />);

        fireEvent.click(await screen.findByTitle('Block judge'));
        expect(mockConfirm).toHaveBeenCalledWith(
            expect.stringContaining('Vịt Con'),
            { variant: 'danger' },
        );
        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(judgeApi.block).not.toHaveBeenCalled();

        mockConfirm.mockResolvedValue(true);
        fireEvent.click(screen.getByTitle('Block judge'));
        await waitFor(() => expect(judgeApi.block).toHaveBeenCalledTimes(1));
        expect(judgeApi.block).toHaveBeenCalledWith(1);
    });

    it('disables only after the confirm is accepted', async () => {
        renderWithClient(<JudgesListPage />);

        fireEvent.click(await screen.findByTitle('Disable judge'));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(
            expect.stringContaining('Vịt Con'),
            { variant: 'danger' },
        ));
        expect(judgeApi.disable).not.toHaveBeenCalled();

        mockConfirm.mockResolvedValue(true);
        fireEvent.click(screen.getByTitle('Disable judge'));
        await waitFor(() => expect(judgeApi.disable).toHaveBeenCalledTimes(1));
        expect(judgeApi.disable).toHaveBeenCalledWith(1);
    });

    it('leaves unblock and enable one tap', async () => {
        apiGet.mockResolvedValue({
            data: { data: [{ ...judge, is_blocked: true, is_disabled: true }], total: 1, page: 1, page_size: 20 },
        });
        renderWithClient(<JudgesListPage />);

        fireEvent.click(await screen.findByTitle('Unblock judge'));
        await waitFor(() => expect(judgeApi.unblock).toHaveBeenCalledWith(1));

        fireEvent.click(screen.getByTitle('Enable judge'));
        await waitFor(() => expect(judgeApi.enable).toHaveBeenCalledWith(1));

        expect(mockConfirm).not.toHaveBeenCalled();
    });
});

describe('admin judge detail', () => {
    it('blocks only after the confirm is accepted', async () => {
        renderWithClient(<JudgeDetailPage />);

        fireEvent.click(await screen.findByRole('button', { name: /Block Judge/ }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(
            expect.stringContaining('Vịt Con'),
            { variant: 'danger' },
        ));
        expect(judgeApi.block).not.toHaveBeenCalled();

        mockConfirm.mockResolvedValue(true);
        fireEvent.click(screen.getByRole('button', { name: /Block Judge/ }));
        await waitFor(() => expect(judgeApi.block).toHaveBeenCalledTimes(1));
        expect(judgeApi.block).toHaveBeenCalledWith(1);
    });

    it('disables only after the confirm is accepted', async () => {
        renderWithClient(<JudgeDetailPage />);

        fireEvent.click(await screen.findByRole('button', { name: /Disable Judge/ }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(
            expect.stringContaining('Vịt Con'),
            { variant: 'danger' },
        ));
        expect(judgeApi.disable).not.toHaveBeenCalled();

        mockConfirm.mockResolvedValue(true);
        fireEvent.click(screen.getByRole('button', { name: /Disable Judge/ }));
        await waitFor(() => expect(judgeApi.disable).toHaveBeenCalledTimes(1));
        expect(judgeApi.disable).toHaveBeenCalledWith(1);
    });
});