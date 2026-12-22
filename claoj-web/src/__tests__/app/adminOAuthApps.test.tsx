import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminOAuthAppApi } from '@/lib/adminApi';
import OAuthAppsAdminPage from '../../app/[locale]/admin/oauth-apps/page';

const confirm = jest.fn();
jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/lib/adminApi', () => ({
    adminOAuthAppApi: { list: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn(), newSecret: jest.fn() },
    adminErrorMessage: (err: { response?: { data?: { error?: string } } }, fallback: string) => err.response?.data?.error ?? fallback,
}));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => confirm }));

const appApi = adminOAuthAppApi as unknown as Record<'list' | 'create' | 'update' | 'delete' | 'newSecret', jest.Mock>;
const quiz = {
    id: 'q1', name: 'Quiz Site', website: 'https://quiz.example.com', redirect_uris: ['https://quiz.example.com/cb'],
    allow_email: false, enabled: true, builtin: false, created_at: '2026-12-01T00:00:00Z',
};
const mcp = { ...quiz, id: 'claoj-mcp', name: 'CLAOJ MCP', builtin: true };

const show = () => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <OAuthAppsAdminPage />
    </QueryClientProvider>
);
const row = async (name: string) => within((await screen.findByText(name)).closest('tr') as HTMLElement);

beforeEach(() => {
    jest.clearAllMocks();
    appApi.list.mockResolvedValue({ data: { data: [mcp, quiz] } });
    confirm.mockResolvedValue(true);
});

it('gives the built-in app only a switch', async () => {
    show();
    const builtin = await row('CLAOJ MCP');
    expect(builtin.getByRole('switch')).toBeInTheDocument();
    expect(builtin.queryAllByRole('button')).toHaveLength(0);
    expect((await row('Quiz Site')).getAllByRole('button')).toHaveLength(3);
});

it('creates an app from one address per line and shows the secret once', async () => {
    appApi.create.mockResolvedValue({ data: { ...quiz, id: 'new-id', secret: 'TOP-SECRET' } });
    show();
    fireEvent.click(await screen.findByRole('button', { name: 'oauthApps.add' }));
    fireEvent.change(screen.getByLabelText('oauthApps.name'), { target: { value: 'Wiki' } });
    fireEvent.change(screen.getByLabelText('oauthApps.website'), { target: { value: 'https://wiki.example.com' } });
    fireEvent.change(screen.getByLabelText('oauthApps.returnAddresses'), { target: { value: 'https://wiki.example.com/a\n\n https://wiki.example.com/b \n' } });
    fireEvent.click(screen.getByRole('button', { name: 'common.create' }));
    expect(await screen.findByText('TOP-SECRET')).toBeInTheDocument();
    expect(screen.getByText('new-id')).toBeInTheDocument();
    expect(appApi.create).toHaveBeenCalledWith({
        name: 'Wiki', website: 'https://wiki.example.com', allow_email: false,
        redirect_uris: ['https://wiki.example.com/a', 'https://wiki.example.com/b'],
    });
    fireEvent.click(screen.getByRole('button', { name: 'common.close' }));
    await waitFor(() => expect(screen.queryByText('TOP-SECRET')).not.toBeInTheDocument());
});

it('keeps the form open with the server error', async () => {
    appApi.create.mockRejectedValue({ response: { status: 400, data: { error: 'return address not allowed' } } });
    show();
    fireEvent.click(await screen.findByRole('button', { name: 'oauthApps.add' }));
    fireEvent.click(screen.getByRole('button', { name: 'common.create' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('return address not allowed');
});

it('edits without touching the switch', async () => {
    appApi.update.mockResolvedValue({ data: quiz });
    show();
    fireEvent.click((await row('Quiz Site')).getByRole('button', { name: 'common.edit' }));
    expect(screen.getByLabelText('oauthApps.returnAddresses')).toHaveValue('https://quiz.example.com/cb');
    fireEvent.click(screen.getByRole('button', { name: 'common.saveChanges' }));
    await waitFor(() => expect(appApi.update).toHaveBeenCalledWith('q1', {
        name: 'Quiz Site', website: 'https://quiz.example.com', allow_email: false, redirect_uris: ['https://quiz.example.com/cb'],
    }));
});

it('asks before switching off, replacing the secret and deleting', async () => {
    confirm.mockResolvedValue(false);
    show();
    const app = await row('Quiz Site');
    fireEvent.click(app.getByRole('switch'));
    fireEvent.click(app.getByRole('button', { name: 'oauthApps.newSecret' }));
    fireEvent.click(app.getByRole('button', { name: 'common.delete' }));
    await waitFor(() => expect(confirm).toHaveBeenCalledTimes(3));
    expect(appApi.update).not.toHaveBeenCalled();
    expect(appApi.newSecret).not.toHaveBeenCalled();
    expect(appApi.delete).not.toHaveBeenCalled();

    confirm.mockResolvedValue(true);
    appApi.update.mockResolvedValue({ data: quiz });
    fireEvent.click(app.getByRole('switch'));
    await waitFor(() => expect(appApi.update).toHaveBeenCalledWith('q1', { enabled: false }));
    appApi.newSecret.mockResolvedValue({ data: { ...quiz, secret: 'FRESH' } });
    fireEvent.click(app.getByRole('button', { name: 'oauthApps.newSecret' }));
    expect(await screen.findByText('FRESH')).toBeInTheDocument();
});
