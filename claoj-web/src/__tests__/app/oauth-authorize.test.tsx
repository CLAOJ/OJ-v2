import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import { leaveTo } from '@/lib/oauth';
import OAuthAuthorizePage from '../../app/[locale]/oauth/authorize/page';

const routerReplace = jest.fn();
let query = 'request=abc';

jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, values?: Record<string, string>) =>
        values ? `${key}:${Object.values(values).join(',')}` : key,
}));
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams(query) }));
jest.mock('@/navigation', () => ({ useRouter: () => ({ replace: routerReplace }) }));
jest.mock('@/lib/oauth', () => ({ leaveTo: jest.fn() }));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn() },
    apiErrorMessage: (err: { response?: { data?: { error?: string } } }, fallback: string) => err.response?.data?.error ?? fallback,
}));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { username: 'alice' }, loading: false }) }));

const get = api.get as jest.Mock;
const post = api.post as jest.Mock;
const leave = leaveTo as jest.Mock;

const request = {
    app: { id: 'quiz', name: 'Quiz Site', website: 'https://quiz.example.com' },
    return_host: 'quiz.example.com', scopes: ['openid', 'profile'], full: false, needs_consent: true,
};

const show = () => render(
    <QueryClientProvider client={new QueryClient()}><OAuthAuthorizePage /></QueryClientProvider>
);

beforeEach(() => {
    jest.resetAllMocks();
    query = 'request=abc';
    post.mockResolvedValue({ data: { redirect_url: 'https://quiz.example.com/cb?code=1' } });
});

it('names the app, where it returns to, what it sees and the account', async () => {
    get.mockResolvedValue({ data: request });
    show();
    expect(await screen.findByRole('heading', { name: 'title:Quiz Site' })).toBeInTheDocument();
    expect(get).toHaveBeenCalledWith('/oauth/requests/abc');
    expect(screen.getByText('returnsTo:quiz.example.com')).toBeInTheDocument();
    expect(screen.getByText('sees.profile')).toBeInTheDocument();
    expect(screen.getByText('notGiven')).toBeInTheDocument();
    expect(screen.getByText('signedInAs:alice')).toBeInTheDocument();
    expect(screen.queryByText('fullWarning')).not.toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
});

it('shows the e-mail address the app will get', async () => {
    get.mockResolvedValue({ data: { ...request, scopes: ['openid', 'email'], email: 'alice@example.com' } });
    show();
    expect(await screen.findByText('seesEmail:alice@example.com')).toBeInTheDocument();
});

it('warns about full access instead', async () => {
    get.mockResolvedValue({ data: { ...request, scopes: ['openid', 'claoj:full'], full: true } });
    show();
    expect(await screen.findByText('fullWarning')).toBeInTheDocument();
    expect(screen.queryByText('notGiven')).not.toBeInTheDocument();
});

it('answers once on a double click and leaves for the app', async () => {
    get.mockResolvedValue({ data: request });
    show();
    const allow = await screen.findByRole('button', { name: 'allow' });
    act(() => { allow.click(); allow.click(); });
    await waitFor(() => expect(leave).toHaveBeenCalledWith('https://quiz.example.com/cb?code=1'));
    expect(post).toHaveBeenCalledTimes(1);
    expect(post).toHaveBeenCalledWith('/oauth/requests/abc', { allow: true });
});

it('sends the refusal on Cancel', async () => {
    get.mockResolvedValue({ data: request });
    show();
    fireEvent.click(await screen.findByRole('button', { name: 'cancel' }));
    await waitFor(() => expect(leave).toHaveBeenCalled());
    expect(post).toHaveBeenCalledWith('/oauth/requests/abc', { allow: false });
});

it('goes on by itself when access was given before', async () => {
    get.mockResolvedValue({ data: { ...request, needs_consent: false } });
    show();
    await waitFor(() => expect(leave).toHaveBeenCalled());
    expect(post).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('button', { name: 'allow' })).not.toBeInTheDocument();
});

it('says when the link is finished, without trying again', async () => {
    get.mockRejectedValue({ response: { status: 404 } });
    show();
    expect(await screen.findByText('expired')).toBeInTheDocument();
    expect(get).toHaveBeenCalledTimes(1);
});

it('does not ask the server without a request id', async () => {
    query = '';
    show();
    expect(await screen.findByText('expired')).toBeInTheDocument();
    expect(get).not.toHaveBeenCalled();
});

it('sends a lost session to the login page and back', async () => {
    get.mockRejectedValue({ response: { status: 401 } });
    show();
    await waitFor(() => expect(routerReplace).toHaveBeenCalledWith(
        `/login?next=${encodeURIComponent('/oauth/authorize?request=abc')}`));
});

it('shows why Allow failed and lets the user try again', async () => {
    get.mockResolvedValue({ data: request });
    post.mockRejectedValueOnce({ response: { status: 403, data: { error: 'sign in again' } } });
    show();
    fireEvent.click(await screen.findByRole('button', { name: 'allow' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('sign in again');
    fireEvent.click(screen.getByRole('button', { name: 'allow' }));
    await waitFor(() => expect(leave).toHaveBeenCalled());
});
