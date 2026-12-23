import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import ConnectedAppsSettingsTab from '@/components/settings/ConnectedAppsSettingsTab';

const confirm = jest.fn();
jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), delete: jest.fn() },
    apiErrorMessage: (err: { response?: { data?: { error?: string } } }, fallback: string) => err.response?.data?.error ?? fallback,
}));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => confirm }));

const get = api.get as jest.Mock;
const remove = api.delete as jest.Mock;
const grant = {
    id: 7, app: { name: 'Quiz Site', website: 'https://quiz.example.com' }, scopes: ['openid', 'profile'],
    created_at: '2026-12-01T00:00:00Z', last_used: '2026-12-20T00:00:00Z',
};

const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <ConnectedAppsSettingsTab />
    </QueryClientProvider>
);

beforeEach(() => { jest.resetAllMocks(); });

it('removes an app only after confirming', async () => {
    get.mockResolvedValueOnce({ data: { data: [grant] } }).mockResolvedValue({ data: { data: [] } });
    remove.mockResolvedValue({ data: {} });
    confirm.mockResolvedValueOnce(false).mockResolvedValue(true);
    show();
    const button = await screen.findByRole('button', { name: /connectedAppsRemove/ });
    expect(screen.getByText('Quiz Site')).toBeInTheDocument();
    expect(screen.getByText('sees.profile')).toBeInTheDocument();
    fireEvent.click(button);
    await waitFor(() => expect(confirm).toHaveBeenCalledTimes(1));
    expect(remove).not.toHaveBeenCalled();
    fireEvent.click(button);
    await waitFor(() => expect(remove).toHaveBeenCalledWith('/oauth/grants/7'));
    expect(await screen.findByText('connectedAppsEmpty')).toBeInTheDocument();
});

it('shows the server error', async () => {
    get.mockRejectedValue({ response: { status: 500, data: { error: 'Server exploded' } } });
    show();
    expect(await screen.findByText('Server exploded')).toBeInTheDocument();
});
