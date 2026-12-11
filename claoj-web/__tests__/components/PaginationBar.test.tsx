import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import { describe, it, expect, jest } from '@jest/globals';
import { PaginationBar } from '@/components/ui/PaginationBar';

// Global setup mocks next-intl as `t(key) => key` with no `rich`; PaginationBar
// uses `t.rich` for the range summary, so give this file a fuller mock.
jest.mock('next-intl', () => ({
    useTranslations: () =>
        Object.assign((key: string) => key, {
            rich: (key: string) => key,
        }),
    NextIntlClientProvider: ({ children }: { children: React.ReactNode }) => children,
}));

const HIDDEN_ON_PHONE = 'max-sm:hidden';

/**
 * The page-number buttons in the middle navigation row. Scoped to that row so
 * the rows-per-page buttons (10 / 20 / 50) are not mistaken for page numbers.
 */
function pageNumberButtons(): HTMLButtonElement[] {
    const nav = screen.getByRole('button', { name: 'previous' }).parentElement as HTMLElement;
    return Array.from(nav.querySelectorAll('button')).filter(
        button => (button.textContent ?? '').trim() !== ''
    );
}

const hiddenOnPhone = (button: HTMLButtonElement) => button.classList.contains(HIDDEN_ON_PHONE);

/** Render `page` of `total` rows at `pageSize` rows per page and return its DOM. */
function renderBar(page: number, total: number, pageSize = 10, onPageChange = () => {}) {
    return render(
        <PaginationBar
            page={page}
            onPageChange={onPageChange}
            total={total}
            pageSize={pageSize}
            onPageSizeChange={() => {}}
        />
    );
}

describe('PaginationBar on phones', () => {
    it('tightens its own padding below sm instead of dropping desktop padding', () => {
        const { container } = renderBar(1, 200);

        const bar = container.firstChild as HTMLElement;
        expect(bar).toHaveClass('px-3');
        expect(bar).toHaveClass('sm:px-6');
        expect(bar).not.toHaveClass('px-6');
    });

    it('shows three page numbers below sm and all five at sm and up', () => {
        renderBar(7, 200); // 20 pages, window 5…9

        const buttons = pageNumberButtons();
        expect(buttons.map(button => button.textContent)).toEqual(['5', '6', '7', '8', '9']);
        expect(buttons.filter(hiddenOnPhone).map(button => button.textContent)).toEqual(['5', '9']);
        expect(buttons.filter(button => !hiddenOnPhone(button)).map(b => b.textContent)).toEqual([
            '6',
            '7',
            '8',
        ]);
        // Nothing else in the row is hidden on a phone: 2 chevrons + 3 numbers.
        expect(screen.getAllByRole('button', { name: /previous|next/ })).toHaveLength(2);
    });

    it('hides the numbers furthest from the current page, never the current one', () => {
        for (const page of [1, 2, 3, 5, 7, 10, 14, 19, 20]) {
            const { container, unmount } = renderBar(page, 200); // 20 pages

            const buttons = pageNumberButtons();
            const visible = buttons.filter(button => !hiddenOnPhone(button));

            expect(visible.map(button => button.textContent)).toHaveLength(3);
            // The page you are on always survives, whichever end of the range it sits in.
            expect(container.querySelector('[aria-current="page"]')).not.toHaveClass(HIDDEN_ON_PHONE);
            // The survivors are the three numbers nearest the current page.
            const distances = visible.map(button => Math.abs(Number(button.textContent) - page));
            expect(Math.max(...distances)).toBeLessThanOrEqual(2);

            unmount();
        }
    });

    it('keeps every page number when the range is three pages or smaller', () => {
        renderBar(2, 30); // 3 pages, window 1…3

        const buttons = pageNumberButtons();
        expect(buttons.map(button => button.textContent)).toEqual(['1', '2', '3']);
        expect(buttons.filter(hiddenOnPhone)).toHaveLength(0);
    });

    it('raises the rows-per-page buttons and the range summary off 11px text', () => {
        const { container } = renderBar(1, 150);

        const sizeButton = screen.getByRole('button', { name: '10' });
        expect(sizeButton).toHaveClass('text-xs');
        expect(sizeButton).not.toHaveClass('text-[11px]');

        const summary = screen.getByText('paginationShowing');
        expect(summary).toHaveClass('text-xs');
        expect(summary).not.toHaveClass('text-[11px]');
        expect(container.innerHTML).not.toContain('text-[11px]');
    });

    it('gives the rows-per-page buttons a phone-size touch target', () => {
        renderBar(1, 150);

        const sizeButton = screen.getByRole('button', { name: '10' });
        expect(sizeButton).toHaveClass('h-10');
        expect(sizeButton).toHaveClass('sm:h-9');
    });

    it('still navigates to a page number on tap', () => {
        const onPageChange = jest.fn();
        renderBar(3, 200, 10, onPageChange);

        // Window for page 3 of 20 is 1…5, so '5' is reachable.
        fireEvent.click(screen.getByRole('button', { name: '5' }));
        expect(onPageChange).toHaveBeenCalledWith(5);
        expect(pageNumberButtons()).toHaveLength(5);
    });
});
