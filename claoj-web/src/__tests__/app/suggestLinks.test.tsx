import { act, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import '@/lib/date';
import api from '@/lib/api';
import SuggestionPageContent from '@/app/[locale]/suggest/[id]/SuggestionPageContent';
import OrganizationRequestContent from '@/app/[locale]/suggest/organization/OrganizationRequestContent';
import SuggestPageContent from '@/app/[locale]/suggest/SuggestPageContent';

// The ways between the forms, a suggestion and the lists.
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), defaults: {} } }));
jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key, useLocale: () => 'vi' }));
jest.mock('next/navigation', () => ({ usePathname: () => '/suggest', useSearchParams: () => new URLSearchParams() }));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => <a href={href} {...props}>{children}</a>,
    useRouter: () => ({ push: jest.fn() }),
}));
let mockUser: object | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
let mockSent: (id: number) => void;
jest.mock('@/components/suggestions/SuggestForm', () => ({ SuggestForm: ({ kind, onSent }: { kind: string; onSent: (id: number) => void }) => { if (kind === 'problem') mockSent = onSent; return null; } }));
jest.mock('@/components/suggestions/OrganizationForm', () => ({ OrganizationForm: () => null }));
jest.mock('@/components/suggestions/RightForm', () => ({ RightForm: () => null }));
jest.mock('@/components/suggestions/SuggestionContent', () => ({ SuggestionContent: () => null }));
jest.mock('@/components/suggestions/History', () => ({ History: () => null }));
jest.mock('@/components/suggestions/Guide', () => ({ Guide: () => null }));

let kind: string;
const show = (page: React.ReactNode) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{page}</QueryClientProvider>,
);

beforeEach(() => {
    mockUser = { username: 'an' };
    window.scrollTo = jest.fn();
    (api.get as jest.Mock).mockImplementation(async (url: string) => {
        if (url === '/me/badges') return { data: { total: 3, suggestions: 3, invitations: 0, organization_requests: 0, organizations: [], contests: [] } };
        if (url === '/suggestions/eligibility') return { data: { signed_in: true, rules: {}, problem: { ok: true }, exam: { ok: true }, organization: { ok: true } } };
        if (url === '/suggestion/7') return { data: { mine: true, suggestion: { id: 7, kind, state: 'waiting', title: 'Tên', sent_at: '2026-12-20T10:00:00Z', content: {} }, events: [], history: [], files: {} } };
        throw new Error(url);
    });
});

it('leads from the form to the list, with the number of unseen answers', async () => {
    show(<SuggestPageContent />);
    expect(await screen.findByText('3')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: /^mine/ })).toHaveAttribute('href', '/suggest/mine');
    expect(screen.queryByRole('list')).not.toBeInTheDocument();
});

it('leads to the suggestion and the list after sending', async () => {
    show(<SuggestPageContent />);
    await screen.findByText('3');
    act(() => mockSent(7));
    const links = [...screen.getByText(/^sent/).querySelectorAll('a')].map(a => a.getAttribute('href'));
    expect(links).toEqual(['/suggest/7', '/suggest/mine']);
});

it('does not offer the lists to who is signed out', () => {
    mockUser = null;
    show(<><SuggestPageContent /><OrganizationRequestContent /></>);
    expect(screen.queryByRole('link', { name: /^(mine|organizationRequests)/ })).not.toBeInTheDocument();
});

it('leads from the request for an organization to the organizations', () => {
    show(<OrganizationRequestContent />);
    expect(screen.getByRole('link', { name: 'organizationRequests' })).toHaveAttribute('href', '/organizations#mine');
});

it.each([['problem', 'back', '/suggest/mine'], ['exam', 'back', '/suggest/mine'],
    ['organization', 'backOrganizations', '/organizations#mine'], ['org_problems', 'backOrganizations', '/organizations#mine']])('goes back from %s to its list', async (k, name, href) => {
    kind = k;
    show(<SuggestionPageContent id="7" />);
    await screen.findByRole('heading', { name: /Tên/ });
    expect(screen.getByRole('link', { name })).toHaveAttribute('href', href);
});
