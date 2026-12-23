import { describe, it, expect, beforeEach, jest } from '@jest/globals';
import { screen, fireEvent, renderWithProviders } from '../test-utils';
import React from 'react';

// jest.Mock from @jest/globals defaults to UnknownFunction, whose arguments are `unknown`.
type AnyMock = jest.Mock<(...args: any[]) => any>;

// Every pane is a heavy, api-driven tab; the strip's own behaviour is what is
// under test, so each pane is replaced by a marker element.
jest.mock('@/components/settings/ProfileSettingsTab', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-profile" />,
}));
jest.mock('@/components/settings/PreferencesSection', () => ({
    __esModule: true,
    PreferencesSection: () => <div data-testid="pane-preferences" />,
}));
jest.mock('@/components/settings/AccountSettingsTab', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-account" />,
}));
jest.mock('@/components/settings/OAuthSettingsTab', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-oauth" />,
}));
jest.mock('@/components/settings/NotificationSettingsTab', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-notifications" />,
}));
jest.mock('@/components/settings/APITokenSettingsTab', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-api-token" />,
}));
jest.mock('@/components/settings/DataExportSettingsTab', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-data-export" />,
}));
jest.mock('@/components/settings/WebAuthnSettings', () => ({
    __esModule: true,
    default: () => <div data-testid="pane-webauthn" />,
}));

jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: { id: 7, username: 'alice' }, loading: false }),
}));

const providers: string[] = [];
jest.mock('@/hooks/useOAuthProviders', () => ({
    useOAuthProviders: () => providers,
}));

// The page opens the connected-accounts pane when it is sent back from the
// OAuth callback with ?tab=oauth.
let mockSearch = '';
jest.mock('next/navigation', () => ({
    useSearchParams: () => new URLSearchParams(mockSearch),
}));

import SettingsPage from '@/app/[locale]/settings/page';

// The mobile strip scrolls sideways, so the active tab has to be brought into
// view; jsdom has no layout and no scrollIntoView at all.
const scrollIntoView = jest.fn();

beforeEach(() => {
    jest.clearAllMocks();
    providers.length = 0;
    mockSearch = '';
    // `any` because jsdom omits the method; the cast keeps the assignment typed.
    (Element.prototype as any).scrollIntoView = scrollIntoView;
});

describe('SettingsPage tab strip', () => {
    it('lists every tab, including OAuth only when a provider is configured', () => {
        const phone = renderWithProviders(<SettingsPage />);
        expect(screen.getAllByRole('button')).toHaveLength(7);
        expect(screen.queryByRole('button', { name: /oauth/ })).toBeNull();
        // Unmount before the next render: two mounted pages share one `screen`.
        phone.unmount();

        providers.push('google');
        renderWithProviders(<SettingsPage />);
        expect(screen.getAllByRole('button')).toHaveLength(8);
        expect(screen.getByRole('button', { name: /oauth/ })).toBeInTheDocument();
    });

    it('opens the tab named by ?tab= when the OAuth callback sends the user back', () => {
        mockSearch = 'tab=oauth';
        providers.push('google');

        renderWithProviders(<SettingsPage />);

        expect(screen.getByTestId('pane-oauth')).toBeInTheDocument();
        expect(screen.queryByTestId('pane-profile')).toBeNull();
    });

    it('scrolls the active tab into view on mount', () => {
        renderWithProviders(<SettingsPage />);

        expect(scrollIntoView).toHaveBeenCalledTimes(1);
        expect(scrollIntoView).toHaveBeenCalledWith({ inline: 'nearest', block: 'nearest' });
        // The outermost call's receiver is the Profile button (the default tab).
        expect((scrollIntoView.mock.instances[0] as HTMLElement).textContent).toBe('profile');
    });

    it('swaps panes and re-centres the strip when another tab is picked', () => {
        renderWithProviders(<SettingsPage />);
        expect(screen.getByTestId('pane-profile')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'apiToken' }));

        expect(screen.getByTestId('pane-api-token')).toBeInTheDocument();
        expect(screen.queryByTestId('pane-profile')).toBeNull();
        // Once for the mount, once for the newly active tab.
        expect(scrollIntoView).toHaveBeenCalledTimes(2);
        expect((scrollIntoView.mock.instances[1] as HTMLElement).textContent).toBe('apiToken');
    });

    it('leaves the scroll alone once the tabs are a vertical list', () => {
        // From `md` up the list is always fully visible, so nothing is scrolled.
        (window.matchMedia as unknown as AnyMock).mockImplementation((query: string) => ({
            matches: query === '(min-width: 48rem)',
            media: query,
            onchange: null,
            addListener: jest.fn(),
            removeListener: jest.fn(),
            addEventListener: jest.fn(),
            removeEventListener: jest.fn(),
            dispatchEvent: jest.fn(),
        }));

        renderWithProviders(<SettingsPage />);

        expect(scrollIntoView).not.toHaveBeenCalled();
    });
});
