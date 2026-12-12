import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect } from '@jest/globals';
import { ConfirmDialog } from '@/components/ui/ConfirmDialog';

// The shared defaults come from the translator now, so this file's next-intl
// mock returns recognisable keys: a hardcoded 'Confirm'/'Cancel' default would
// fail these tests instead of '#confirm'/'#cancel'.
jest.mock('next-intl', () => ({
    useTranslations: () => (key: string) => `#${key}`,
    NextIntlClientProvider: ({ children }: { children: React.ReactNode }) => children,
}));

const CLOSE = '#close';
const CONFIRM = '#confirm';
const CANCEL = '#cancel';

const renderOpen = (onClose: () => void = () => {}) =>
    render(
        <ConfirmDialog
            isOpen
            onClose={onClose}
            onConfirm={() => {}}
            title="Delete User"
            description="Are you sure?"
        />
    );

describe('ConfirmDialog', () => {
    it('keeps the panel fixed, not in document flow', () => {
        renderOpen();

        const panel = screen.getByRole('dialog');
        expect(panel).toHaveClass('fixed');
        expect(panel).not.toHaveClass('relative');
        // The width the caller passed on DialogContent reaches the panel.
        expect(panel).toHaveClass('sm:max-w-md');
    });

    it('closes through the cancel handler from the header close button', () => {
        const onClose = jest.fn();
        renderOpen(onClose);

        const close = screen.getByRole('button', { name: CLOSE });
        // The close control sits in the header, next to the title, so it stays
        // put while a long body scrolls.
        expect(close.parentElement).toContainElement(screen.getByText('Delete User'));

        fireEvent.click(close);

        expect(onClose).toHaveBeenCalledTimes(1);
    });

    it('starts on Cancel when no phrase is required', async () => {
        renderOpen();

        await waitFor(() =>
            expect(document.activeElement).toBe(screen.getByRole('button', { name: CANCEL }))
        );
    });
});

describe('ConfirmDialog keyboard focus', () => {
    const renderWithPhrase = () =>
        render(
            <ConfirmDialog
                isOpen
                onClose={() => {}}
                onConfirm={() => {}}
                title="Delete User"
                description="Are you sure?"
                confirmPhrase="dct05"
            />
        );

    it('starts on the phrase field and keeps every control in the Tab cycle', async () => {
        renderWithPhrase();

        const phrase = screen.getByRole('textbox');
        const close = screen.getByRole('button', { name: CLOSE });
        const confirm = screen.getByRole('button', { name: CONFIRM });

        // The close button is the first focusable now, but the phrase field must
        // still get focus on open.
        await waitFor(() => expect(document.activeElement).toBe(phrase));

        // The confirm button only becomes focusable once the phrase matches.
        fireEvent.change(phrase, { target: { value: 'dct05' } });

        // Tab from the last control wraps to the first focusable element: the
        // close button, not past it.
        confirm.focus();
        fireEvent.keyDown(confirm, { key: 'Tab' });
        expect(document.activeElement).toBe(close);

        // Shift+Tab from that first element wraps to the last control instead of
        // escaping the modal.
        fireEvent.keyDown(close, { key: 'Tab', shiftKey: true });
        expect(document.activeElement).toBe(confirm);
    });

    it('focuses the phrase field through the trap, not native autofocus', async () => {
        renderWithPhrase();

        const phrase = await waitFor(() => {
            const el = screen.getByRole('textbox');
            expect(document.activeElement).toBe(el);
            return el;
        });
        // The native attribute moved focus before the trap could remember the
        // opener, so the confirmation lost the row action that opened it.
        expect(phrase).not.toHaveAttribute('autofocus');
        expect(phrase).toHaveAttribute('data-dialog-initial-focus', 'true');
    });

    it('returns focus to the opener when the confirmation unmounts', async () => {
        const opener = document.createElement('button');
        opener.textContent = 'Delete row';
        document.body.appendChild(opener);
        opener.focus();

        const Wrapper = ({ show }: { show: boolean }) =>
            show ? (
                <ConfirmDialog
                    isOpen
                    onClose={() => {}}
                    onConfirm={() => {}}
                    title="Delete User"
                    description="Are you sure?"
                    confirmPhrase="dct05"
                />
            ) : null;

        const { rerender } = render(<Wrapper show />);
        await waitFor(() => expect(screen.getByRole('dialog')).toBeInTheDocument());

        rerender(<Wrapper show={false} />);

        expect(document.activeElement).toBe(opener);
        document.body.removeChild(opener);
    });

    it('labels the action buttons through the translator', () => {
        render(
            <ConfirmDialog
                isOpen
                onClose={() => {}}
                onConfirm={() => {}}
                title="Delete User"
                description="Are you sure?"
                confirmText="Delete"
                cancelText="Keep"
            />
        );

        // Explicit labels still win over the translated defaults.
        expect(screen.getByRole('button', { name: 'Delete' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Keep' })).toBeInTheDocument();
    });
});