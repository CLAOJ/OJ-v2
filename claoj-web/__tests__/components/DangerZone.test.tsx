import { describe, it, expect, beforeEach, jest } from '@jest/globals';

// jest.Mock from @jest/globals defaults to UnknownFunction, which types resolved values as never.
type AnyMock = jest.Mock<(...args: any[]) => any>;

import { screen, fireEvent, waitFor } from '@testing-library/react';
import { renderWithProviders } from '../test-utils';
import { DangerZone } from '@/components/settings/account/DangerZone';

jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: {
        post: jest.fn(),
    },
}));

jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

// The signed-in account the settings page would show. `logout` is what clears
// the client's copy of the session, so the test asserts it is called.
const mockLogout = jest.fn<() => Promise<void>>();
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({
        user: { id: 7, username: 'alice', is_admin: false, is_staff: false },
        loading: false,
        logout: mockLogout,
    }),
}));

const mockPush = jest.fn();
jest.mock('@/navigation', () => ({
    useRouter: () => ({ push: mockPush, replace: jest.fn(), prefetch: jest.fn() }),
}));

import api from '@/lib/api';
import { toast } from 'sonner';

const post = api.post as unknown as AnyMock;

function openDialog() {
    renderWithProviders(<DangerZone />);
    fireEvent.click(screen.getByRole('button', { name: 'deleteAccount' }));
}

function typeConfirm(value: string) {
    fireEvent.change(screen.getByLabelText('deleteAccountConfirmLabel'), { target: { value } });
}

function typePassword(value: string) {
    fireEvent.change(screen.getByLabelText('passwordLabel'), { target: { value } });
}

describe('DangerZone', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockLogout.mockResolvedValue(undefined);
    });

    it('keeps confirm disabled until the typed username matches', () => {
        openDialog();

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

    it('posts the password and typed username, then logs out and redirects home', async () => {
        post.mockResolvedValue({ data: { message: 'account deleted' } });

        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        fireEvent.click(screen.getByRole('button', { name: 'confirm' }));

        await waitFor(() => {
            expect(post).toHaveBeenCalledWith('/auth/account/delete', {
                password: 'secret123',
                confirm: 'alice',
            });
        });
        await waitFor(() => expect(mockLogout).toHaveBeenCalled());
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/'));
        expect(toast.success).toHaveBeenCalledWith('deleteAccountSuccess');
    });

    it('shows a translated wrong-password message inline instead of the API string', async () => {
        post.mockRejectedValue({
            response: { status: 401, data: { error: 'current password is incorrect' } },
        });

        openDialog();
        typeConfirm('alice');
        typePassword('nope');
        fireEvent.click(screen.getByRole('button', { name: 'confirm' }));

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountWrongPassword');
        expect(screen.queryByText('current password is incorrect')).not.toBeInTheDocument();
        expect(mockLogout).not.toHaveBeenCalled();
        expect(mockPush).not.toHaveBeenCalled();
    });

    it('explains that admin accounts cannot be deleted on a 403', async () => {
        post.mockRejectedValue({
            response: {
                status: 403,
                data: { error: 'admin accounts cannot be deleted', message: 'This account is a staff account.' },
            },
        });

        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        fireEvent.click(screen.getByRole('button', { name: 'confirm' }));

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountAdminBlocked');
    });

    it('falls back to a generic message for any other failure', async () => {
        post.mockRejectedValue({ response: { status: 500, data: {} } });

        openDialog();
        typeConfirm('alice');
        typePassword('secret123');
        fireEvent.click(screen.getByRole('button', { name: 'confirm' }));

        expect(await screen.findByRole('alert')).toHaveTextContent('deleteAccountError');
    });
});