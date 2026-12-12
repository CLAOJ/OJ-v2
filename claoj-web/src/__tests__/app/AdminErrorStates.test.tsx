import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import { adminCommentLockApi } from '@/lib/adminApi';
import NameStylesAdminPage from '../../app/[locale]/admin/name-styles/page';
import AdminCommentLocksPage from '../../app/[locale]/admin/comment-locks/page';

jest.mock('next-intl', () => ({
    useTranslations: () => {
        const translate = (key: string) => key;
        return Object.assign(translate, { rich: (key: string) => key });
    },
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), put: jest.fn() } }));
jest.mock('@/lib/adminApi', () => ({
    adminCommentLockApi: { list: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
}));
jest.mock('@/hooks/useListParams', () => ({
    useListParams: () => ({ page: 1, filters: {}, setFilters: jest.fn(), setPage: jest.fn(), reset: jest.fn() }),
}));

const apiGet = api.get as jest.Mock;
const lockApi = adminCommentLockApi as unknown as Record<'list' | 'create' | 'update' | 'delete', jest.Mock>;

const renderWithQuery = (ui: React.ReactElement) => {
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
    });
    return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>);
};

beforeEach(() => {
    jest.clearAllMocks();
});

describe('a failed list query', () => {
    it('shows the API message with Retry, and Retry refetches', async () => {
        apiGet
            .mockRejectedValueOnce({ response: { status: 500, data: { error: 'Server exploded' } } })
            .mockResolvedValueOnce({ data: { styles: { staff: { color: '', bold: false, strike: false, prefix: '' } }, users: {} } });

        renderWithQuery(<NameStylesAdminPage />);

        // The failure is reported, not left behind an endless "loading".
        expect(await screen.findByText('Server exploded')).toBeInTheDocument();
        expect(apiGet).toHaveBeenCalledTimes(1);

        fireEvent.click(screen.getByRole('button', { name: /retry/ }));

        await waitFor(() => expect(apiGet).toHaveBeenCalledTimes(2));
        // The page recovers into the editor after the successful refetch.
        expect(await screen.findByRole('heading', { name: 'title' })).toBeInTheDocument();
        expect(screen.queryByText('Server exploded')).not.toBeInTheDocument();
    });

    it('falls back to the translated message when the API sends none', async () => {
        apiGet.mockRejectedValueOnce({ response: { status: 500, data: {} } });

        renderWithQuery(<NameStylesAdminPage />);

        expect(await screen.findByText('loadFailed')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: /retry/ })).toBeInTheDocument();
    });
});

describe('a CRUD dialog while the request runs', () => {
    it('sends one request when Create is clicked twice', async () => {
        lockApi.list.mockResolvedValue({ data: { data: [], total: 0 } });
        let settle: (value: unknown) => void = () => {};
        lockApi.create.mockReturnValue(new Promise(resolve => { settle = resolve; }));

        renderWithQuery(<AdminCommentLocksPage />);
        await screen.findByText('commentLocks.empty');

        fireEvent.click(screen.getByRole('button', { name: /commentLocks.addButton/ }));
        fireEvent.change(await screen.findByLabelText('commentLocks.pageLabel'), { target: { value: 'p/aplusb' } });

        const create = screen.getByRole('button', { name: 'common.create' });
        fireEvent.click(create);
        fireEvent.click(create);

        expect(lockApi.create).toHaveBeenCalledTimes(1);
        expect(create).toBeDisabled();

        settle({ data: {} });
        await waitFor(() => expect(lockApi.create).toHaveBeenCalledTimes(1));
    });
});