import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import dayjs from 'dayjs';
import 'dayjs/locale/vi';
import ProblemClarificationsPage from '@/app/[locale]/admin/problems/[code]/clarifications/page';
import { problemClarificationApi } from '@/lib/api';
import { toast } from 'sonner';

// The page is rendered with the Vietnamese catalog, so the assertions read the
// strings a vi admin actually sees.
jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/vi.json');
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
    return { useTranslations, useLocale: () => 'vi', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('next/navigation', () => ({
    useParams: () => ({ code: 'aplusb' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn(), prefetch: jest.fn() }),
}));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    problemClarificationApi: {
        getClarifications: jest.fn(),
        createClarification: jest.fn(),
        deleteClarification: jest.fn(),
    },
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const api = problemClarificationApi as jest.Mocked<typeof problemClarificationApi>;
const toastError = toast.error as jest.Mock;

const clarification = {
    id: 12,
    problem: 'aplusb',
    description: 'Test case yếu ở subtask 2.',
    date: new Date(Date.now() - 3 * 3600 * 1000).toISOString(),
};

function renderPage() {
    api.getClarifications.mockResolvedValue({ data: { data: [clarification] } } as never);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
    return render(<QueryClientProvider client={qc}><ProblemClarificationsPage /></QueryClientProvider>);
}

beforeAll(() => {
    // DayjsLocale sets this globally for the app; the page reads it through src/lib/date.ts.
    dayjs.locale('vi');
});
afterAll(() => dayjs.locale('en'));

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    api.deleteClarification.mockResolvedValue({ data: { success: true } } as never);
    api.createClarification.mockResolvedValue({ data: { success: true } } as never);
});

describe('admin problem clarifications', () => {
    it('writes the relative timestamp in the site language', async () => {
        renderPage();

        expect(await screen.findByText(clarification.description)).toBeInTheDocument();
        // date-fns would print "about 3 hours ago" here; the dayjs helper follows /vi.
        expect(await screen.findByText('3 giờ trước')).toBeInTheDocument();
    });

    it('asks before deleting, and deletes nothing when the admin cancels', async () => {
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: 'Xóa câu hỏi giải đáp #12' }));

        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(mockConfirm).toHaveBeenCalledWith('Xóa câu hỏi giải đáp #12?', { variant: 'danger' });
        expect(api.deleteClarification).not.toHaveBeenCalled();
    });

    it('deletes the clarification once the admin confirms', async () => {
        mockConfirm.mockResolvedValue(true);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: 'Xóa câu hỏi giải đáp #12' }));

        await waitFor(() => expect(api.deleteClarification).toHaveBeenCalledWith(12));
    });

    it('refuses an empty description with a Vietnamese toast, not an alert', async () => {
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Thêm mục làm rõ/ }));
        fireEvent.click(await screen.findByRole('button', { name: 'Tạo làm rõ' }));

        await waitFor(() => expect(toastError).toHaveBeenCalledWith('Vui lòng nhập nội dung.'));
        expect(api.createClarification).not.toHaveBeenCalled();
    });

    it('reports a failed create through a toast in the site language', async () => {
        api.createClarification.mockRejectedValue({ response: { status: 500, data: {} } } as never);
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: /Thêm mục làm rõ/ }));
        const textarea = await screen.findByPlaceholderText(/Nhập nội dung làm rõ/);
        fireEvent.change(textarea, { target: { value: 'Câu hỏi mới' } });
        fireEvent.click(screen.getByRole('button', { name: 'Tạo làm rõ' }));

        await waitFor(() => expect(api.createClarification).toHaveBeenCalled());
        await waitFor(() => expect(toastError).toHaveBeenCalledWith('Không gửi được câu hỏi giải đáp.'));
    });
});
