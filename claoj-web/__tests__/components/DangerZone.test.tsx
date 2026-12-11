import { describe, it, expect, beforeEach, jest } from '@jest/globals';

// jest.Mock from @jest/globals defaults to UnknownFunction, which types resolved values as never.
type AnyMock = jest.Mock<(...args: any[]) => any>;

import { screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { renderWithProviders } from '../test-utils';
import { AuthProvider, useAuth } from '@/components/providers/AuthProvider';
import { DangerZone } from '@/components/settings/account/DangerZone';

// Only the network is stubbed. The real AuthProvider is mounted, so the tests
// exercise what `clearSession()` actually does to the signed-in state — the
// review of the first pass found `logout()` there hard-navigated to /login.
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: {
        post: jest.fn(),
        get: jest.fn(),
    },
}));

jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockPush = jest.fn();
jest.mock('@/navigation', () => ({
    useRouter: () => ({ push: mockPush, replace: jest.fn(), prefetch: jest.fn() }),
}));

import api from '@/lib/api';
import { toast } from 'sonner';

const post = api.post as unknown as AnyMock;
const get = api.get as unknown as AnyMock;

const USER = { id: 7, username: 'alice', is_admin: false, is_staff: false };

// Flipped once the delete request goes out: after that point the server has no
// session left, so a `/user/me` probe has to fail like the real one does.
let sessionAlive = true;

/** Exposes the provider's own view of the session. */
function SessionProbe() {
    const { user } = useAuth();
    return <div data-testid="session">{user ? user.username : 'signed out'}</div>;
}

// The client the provider empties on clearSession(); tests inspect it.
let client: QueryClient;

function renderSignedIn() {
    renderWithProviders(
        <AuthProvider>
            <SessionProbe />
            <DangerZone />
        </AuthProvider>,
        { queryClient: client }
    );
}

/** Renders signed in as `alice` and waits until the session is settled. */
async function mountSignedIn() {
    renderSignedIn();
    await waitFor(() => expect(screen.getByTestId('session')).toHaveTextContent('alice'));
}

function openDialog() {
    fireEvent.click(screen.getByRole('button', { name: 'deleteAccount' }));
}

function confirmInput() {
    return screen.getByLabelText('deleteAccountConfirmLabel');
}

function passwordInput() {
    return screen.getByLabelText('passwordLabel');
}

function typeConfirm(value: string) {
    fireEvent.change(confirmInput(), { target: { value } });
}

function typePassword(value: string) {
    fireEvent.change(passwordInput(), { target: { value } });
}

function submit() {
    fireEvent.click(screen.getByRole('button', { name: 'confirm' }));
}

describe('DangerZone', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        sessionAlive = true;
        client = new QueryClient();
        get.mockImplementation((url: string) =>
            url === '/user/me'
                ? sessionAlive
                    ? Promise.resolve({ status: 200, data: USER })
                    : Promise.reject({ response: { status: 401 } })
                : Promise.resolve({ status: 200, data: {} })
        );
        post.mockImplementation((url: string) => {
            if (url === '/auth/account/delete') sessionAlive = false;
            return Promise.resolve({ data: { message: 'account deleted' } });
        });
    });

    it('keeps confirm disabled until the typed username matches', async () => {
        await mountSignedIn();
        openDialog();

        // The confirm field is wired to the signed-in account.
        expect(confirmInput()).toHaveAttribute('placeholder', 'alice');
        expect(confirmInput()).toHaveAttribute('autocomplete', 'off');
        expect(passwordInput()).toHaveAttribute('autocomplete', 'current-password');

        const confirm = screen.getByRole('button', { name: 'confirm' });
        expect(confirm).toBeDisabled();

        typeConfirm('alic');
        expect(confirm).toBeDisabled();

        typeConfirm('alice');
        expect(confirm).toBeEnabled();

        // One keystroke too many is still a mismatch.
        typeConfirm('alice2');
        expect(confirm).toBeDisabled();
    });

    it('posts the password and typed username, signs the client out and redirects home', async () => {
        await mountSignedIn();
        client.setQueryData(['notifications', 'unread'], 4);
        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        submit();

        await waitFor(() => {
            expect(post).toHaveBeenCalledWith('/auth/account/delete', {
                password: 'secret123',
                confirm: 'alice',
            });
        });
        // The endpoint closed the session itself, so logout must not run again.
        expect(post).not.toHaveBeenCalledWith('/auth/logout');
        await waitFor(() => expect(screen.getByTestId('session')).toHaveTextContent('signed out'));
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/'));
        expect(toast.success).toHaveBeenCalledWith('deleteAccountSuccess');
        // No full page load on this path, so the deleted user's private data
        // must not survive in the cache.
        expect(client.getQueryData(['notifications', 'unread'])).toBeUndefined();
    });

    it('clears the dialog fields when it closes', async () => {
        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        submit();
        await waitFor(() => expect(post).toHaveBeenCalled());

        // Reopening after the round trip must start empty, not pre-filled.
        openDialog();
        expect(confirmInput()).toHaveValue('');
        expect(passwordInput()).toHaveValue('');
    });

    it('shows a translated wrong-password message inline instead of the API string', async () => {
        post.mockRejectedValue({
            response: { status: 401, data: { error: 'current password is incorrect' } },
        });

        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('nope');
        submit();

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountWrongPassword');
        expect(screen.queryByText('current password is incorrect')).not.toBeInTheDocument();
        expect(screen.getByTestId('session')).toHaveTextContent('alice');
        expect(mockPush).not.toHaveBeenCalled();
    });

    // A 401 that is not the coded password failure is a different answer (an
    // expired session, a missing account), so it must not read as "wrong
    // password".
    it('uses the generic failure text for a 401 with any other reason', async () => {
        post.mockRejectedValue({ response: { status: 401, data: { error: 'access token required' } } });

        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        submit();

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountError');
        expect(screen.queryByText('deleteAccountWrongPassword')).not.toBeInTheDocument();
    });

    // The server's `message` is English prose written for the API, so it stays
    // out of the UI: every answer is translated, whatever status carries it.
    it('uses the generic failure text for a 403 with any other reason', async () => {
        post.mockRejectedValue({ response: { status: 403, data: { message: 'some other refusal' } } });

        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        submit();

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountError');
        expect(screen.queryByText('deleteAccountAdminBlocked')).not.toBeInTheDocument();
        expect(screen.queryByText('some other refusal')).not.toBeInTheDocument();
    });

    it('explains that admin accounts cannot be deleted on a 403', async () => {
        post.mockRejectedValue({
            response: {
                status: 403,
                data: { error: 'admin accounts cannot be deleted', message: 'This account is a staff account.' },
            },
        });

        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        submit();

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountAdminBlocked');
    });

    it('falls back to a generic message for any other failure', async () => {
        post.mockRejectedValue({ response: { status: 500, data: {} } });

        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        submit();

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountError');
    });

    it('drops the error as soon as a field is edited again', async () => {
        post.mockRejectedValue({ response: { status: 401, data: { error: 'current password is incorrect' } } });

        await mountSignedIn();
        openDialog();
        typeConfirm('alice');
        typePassword('nope');
        submit();
        await screen.findByRole('alert');

        typePassword('better');
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });
});
