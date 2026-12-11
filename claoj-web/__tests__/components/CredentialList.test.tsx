import { describe, it, expect, beforeEach, jest } from '@jest/globals';

type DeleteMock = jest.Mock<(id: string, password: string) => Promise<{ data: unknown }>>;

import { screen, fireEvent, waitFor } from '@testing-library/react';
import { renderWithProviders } from '../test-utils';
import { CredentialList } from '@/components/settings/webauthn/CredentialList';
import type { WebAuthnCredential } from '@/types';

jest.mock('@/lib/api', () => ({
    __esModule: true,
    webauthnApi: {
        updateCredential: jest.fn(),
        deleteCredential: jest.fn(),
    },
}));

import { webauthnApi } from '@/lib/api';

const deleteCredential = webauthnApi.deleteCredential as unknown as DeleteMock;

const credentials: WebAuthnCredential[] = [
    { id: 1, name: 'Laptop', cred_id: 'cred-id-laptop-0123456789abcdef', counter: 0 },
    { id: 2, name: 'Phone', cred_id: 'cred-id-phone-0123456789abcdef', counter: 0 },
];

describe('CredentialList deletion', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        deleteCredential.mockResolvedValue({ data: { message: 'ok' } });
    });

    it('asks for the password of the credential whose delete button was pressed', async () => {
        const { container } = renderWithProviders(<CredentialList credentials={credentials} />);

        const deleteButtons = screen.getAllByRole('button', { name: 'deleteCredential' });
        expect(deleteButtons).toHaveLength(2);

        fireEvent.click(deleteButtons[1]);

        expect(screen.getByText('enterPasswordConfirmDeletion')).toBeInTheDocument();

        const passwordInput = container.querySelector('input[type="password"]');
        expect(passwordInput).not.toBeNull();
        fireEvent.change(passwordInput as HTMLInputElement, { target: { value: 'hunter2' } });
        fireEvent.click(screen.getByRole('button', { name: 'confirmDelete' }));

        await waitFor(() => {
            expect(deleteCredential).toHaveBeenCalledWith('2', 'hunter2');
        });
        expect(deleteCredential).toHaveBeenCalledTimes(1);
    });

    it('closes the confirmation panel on cancel without calling the API', () => {
        renderWithProviders(<CredentialList credentials={credentials} />);

        fireEvent.click(screen.getAllByRole('button', { name: 'deleteCredential' })[0]);
        expect(screen.getByText('enterPasswordConfirmDeletion')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'cancel' }));

        expect(screen.queryByText('enterPasswordConfirmDeletion')).not.toBeInTheDocument();
        expect(deleteCredential).not.toHaveBeenCalled();
    });
});