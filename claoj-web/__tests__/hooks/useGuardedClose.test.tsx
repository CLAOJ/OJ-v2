import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { useGuardedClose } from '@/hooks/useGuardedClose';

jest.mock('next-intl', () => ({
    useTranslations: (ns?: string) => (key: string) => (ns ? `${ns}.${key}` : key),
}));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

/** Calls the guarded close the way every pop-up does. */
function Probe({ dirty, close }: { dirty: boolean; close: () => void }) {
    const guardedClose = useGuardedClose(dirty, close);
    return (
        <button type="button" onClick={() => { void guardedClose(); }}>
            close
        </button>
    );
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(true);
});

describe('useGuardedClose', () => {
    it('closes at once when clean', () => {
        const close = jest.fn();
        render(<Probe dirty={false} close={close} />);

        fireEvent.click(screen.getByRole('button', { name: 'close' }));

        expect(close).toHaveBeenCalledTimes(1);
        expect(mockConfirm).not.toHaveBeenCalled();
    });

    it('asks and closes when dirty and confirmed', async () => {
        const close = jest.fn();
        render(<Probe dirty close={close} />);

        fireEvent.click(screen.getByRole('button', { name: 'close' }));

        await waitFor(() => expect(close).toHaveBeenCalledTimes(1));
        expect(mockConfirm).toHaveBeenCalledTimes(1);
        expect(mockConfirm).toHaveBeenCalledWith('Common.discardMessage', {
            variant: 'warning',
            title: 'Common.discardTitle',
            confirmText: 'Common.discardConfirm',
        });
    });

    it('stays open when dirty and the user cancels', async () => {
        mockConfirm.mockResolvedValue(false);
        const close = jest.fn();
        render(<Probe dirty close={close} />);

        fireEvent.click(screen.getByRole('button', { name: 'close' }));

        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(close).not.toHaveBeenCalled();
    });
});