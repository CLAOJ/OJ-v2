import React from 'react';
import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, jest, beforeEach } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

// `t.rich` is used by the pagination bar; the global mock only has the plain
// translation function.
jest.mock('next-intl', () => ({
    useTranslations: () =>
        Object.assign((key: string) => key, {
            rich: (key: string) => key,
        }),
    NextIntlClientProvider: ({ children }: { children: React.ReactNode }) => children,
}));

// The global mock turns Link into a bare jest.fn(), which cannot be rendered.
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
}));

jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: null }),
}));

jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: {
        get: jest.fn(() => Promise.resolve({ data: { data: [], total: 0 } })),
    },
}));

// Breakpoint under test; the phone layout is the interesting one.
let mockWide = false;
jest.mock('@/hooks/useMediaQuery', () => ({ useMediaQuery: () => mockWide }));

import ProblemsPageContent from '@/app/[locale]/problems/ProblemsPageContent';

function renderPage() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <ProblemsPageContent />
        </QueryClientProvider>
    );
}

const panel = () => document.querySelector('details') as HTMLDetailsElement;

/**
 * What a browser does when someone taps the summary: jsdom flips the
 * `open` attribute but never reports the toggle, so report it.
 */
function userTogglesSummary(open: boolean) {
    panel().open = open;
    // `toggle` is not in RTL's event map, and React listens for it directly.
    fireEvent(panel(), new Event('toggle', { bubbles: true }));
}

describe('ProblemsPageContent filter panel', () => {
    beforeEach(() => {
        mockWide = false;
    });

    it('folds the filters behind a "Filters" summary on phones', async () => {
        renderPage();

        await waitFor(() => expect(panel()).not.toHaveAttribute('open'));
        expect(screen.getByText('filters')).toBeInTheDocument();
        // No count badge while nothing narrows the list.
        expect(screen.queryByText('filtersActive')).not.toBeInTheDocument();
    });

    it('renders the filters unfolded on a wide screen with no filter applied', () => {
        mockWide = true;
        renderPage();

        // Open on the first render, not on a later pass: the wide layout has
        // nothing applied and must not move once.
        expect(panel()).toHaveAttribute('open');
        expect(screen.queryByText('filtersActive')).not.toBeInTheDocument();
    });

    it('unfolds on a phone as soon as a filter is applied, and counts it', async () => {
        mockWide = false;
        renderPage();
        await waitFor(() => expect(panel()).not.toHaveAttribute('open'));

        // The solved-status toggle inside the (still folded) panel.
        fireEvent.click(screen.getByRole('button', { name: 'solved' }));

        await waitFor(() => expect(panel()).toHaveAttribute('open'));
        expect(screen.getByText('filtersActive')).toBeInTheDocument();
    });

    it('stays open when the last filter is cleared', async () => {
        mockWide = false;
        renderPage();
        await waitFor(() => expect(panel()).not.toHaveAttribute('open'));

        // Open it by hand, search for something, then empty the box again.
        userTogglesSummary(true);
        const search = screen.getByPlaceholderText('searchPlaceholder');
        fireEvent.change(search, { target: { value: 'dijkstra' } });
        await waitFor(() => expect(panel()).toHaveAttribute('open'));
        expect(screen.getByText('filtersActive')).toBeInTheDocument();

        fireEvent.change(search, { target: { value: '' } });

        // The count drops, but only the user may close the panel.
        expect(screen.queryByText('filtersActive')).not.toBeInTheDocument();
        expect(panel()).toHaveAttribute('open');
    });

    it('lets the user fold the panel again on a phone', async () => {
        mockWide = false;
        renderPage();
        await waitFor(() => expect(panel()).not.toHaveAttribute('open'));

        userTogglesSummary(true);
        fireEvent.click(screen.getByRole('button', { name: 'solved' }));
        await waitFor(() => expect(panel()).toHaveAttribute('open'));

        userTogglesSummary(false);
        expect(panel()).not.toHaveAttribute('open');
    });

    it('opens again for the next filter after a user fold', async () => {
        mockWide = false;
        renderPage();
        await waitFor(() => expect(panel()).not.toHaveAttribute('open'));

        // Fold it by hand, then apply a filter: opening is allowed to be automatic.
        userTogglesSummary(true);
        userTogglesSummary(false);
        fireEvent.click(screen.getByRole('button', { name: 'solved' }));

        expect(panel()).toHaveAttribute('open');
    });
});
