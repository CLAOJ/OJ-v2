import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import { describe, it, expect } from '@jest/globals';
import { ConfirmDialog } from '@/components/ui/ConfirmDialog';

// Global setup mocks next-intl with `t(key) => key`; give this file a real label
// so the close button's accessible name is readable.
jest.mock('next-intl', () => ({
    useTranslations: () => (key: string) => ({ close: 'Close' })[key] ?? key,
    NextIntlClientProvider: ({ children }: { children: React.ReactNode }) => children,
}));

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

        const close = screen.getByRole('button', { name: 'Close' });
        // The close control sits in the header, next to the title, so it stays
        // put while a long body scrolls.
        expect(close.parentElement).toContainElement(screen.getByText('Delete User'));

        fireEvent.click(close);

        expect(onClose).toHaveBeenCalledTimes(1);
    });
});