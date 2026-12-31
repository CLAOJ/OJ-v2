import { render, screen } from '@testing-library/react';
import MobileMenu from '@/components/navbar/MobileMenu';
import UserMenu from '@/components/navbar/UserMenu';

jest.mock('@/navigation', () => ({
    // prefetch is Next's, not an anchor attribute.
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode; prefetch?: boolean }) =>
        <a href={href} {...props} {...{ prefetch: undefined }}>{children}</a>,
    usePathname: () => '/',
}));
// Its requests are not what these cases look at.
let mockOwn: { href: string; key: string; Icon: () => null; count: number }[] = [];
jest.mock('@/lib/badges', () => ({ useBadges: (enabled: boolean) => (enabled ? { contests: [{ key: 'tin9', name: 'Tin 9', questions: 2 }] } : undefined) }));
jest.mock('@/components/navbar/useOwnLinks', () => ({ useOwnLinks: (open: boolean) => ({ links: open ? mockOwn : [], total: open ? 3 : 0 }) }));
let mockUser: { username: string; permissions: string[]; is_staff?: boolean; admin_pages?: string[] };
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: mockUser, loading: false, logout: jest.fn() }),
}));
jest.mock('@/hooks/useNewAchievements', () => ({ useNewAchievements: () => ({ count: 0 }) }));
jest.mock('@/components/navbar/ThemeToggle', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/navbar/LanguageSwitcher', () => ({ __esModule: true, default: () => null }));

let locked: 'exam' | 'contest' | undefined;
afterEach(() => { locked = undefined; mockOwn = []; });
const menus = {
    desktop: () => <UserMenu username="bob" isStaff={!!mockUser.is_staff} isOpen
        onToggle={jest.fn()} onClose={jest.fn()} onLogout={jest.fn()} locked={locked} />,
    mobile: () => <MobileMenu isOpen onToggle={jest.fn()} links={[]} locked={locked} />,
};

describe.each(Object.entries(menus))('%s menu', (_, menu) => {
    const hrefs = () => [...document.querySelectorAll('a[href^="/admin"]')].map(a => a.getAttribute('href'));

    it('leads whoever may open an admin page to the admin area, with only the shortcuts that open', () => {
        // is_staff of GET /user/me: some admin page opens.
        mockUser = { username: 'bob', permissions: ['judge.edit_lesson'], is_staff: true, admin_pages: ['lessons'] };
        const { unmount } = render(menu());
        expect(hrefs()).toEqual(['/admin']);
        unmount();
        mockUser = { username: 'bob', permissions: ['judge.add_problem', 'judge.edit_own_problem'], is_staff: true, admin_pages: ['problems'] };
        render(menu());
        expect(hrefs()).toEqual(['/admin', _ === 'desktop' ? '/admin/problems/create' : '/admin/problems']);
    });

    it('has no way to the admin area for others', () => {
        mockUser = { username: 'bob', permissions: [] };
        render(menu());
        expect(screen.getByText('logout')).toBeInTheDocument();
        expect(hrefs()).toEqual([]);
    });

    it('leads to the own organization and suggestions, but not in an exam', () => {
        mockUser = { username: 'bob', permissions: [] };
        mockOwn = [{ href: '/organization/4-lop', key: 'myOrganizations', Icon: () => null, count: 3 }];
        const { unmount } = render(menu());
        expect(screen.getByText('myOrganizations').closest('a')).toHaveAttribute('href', '/organization/4-lop');
        expect(screen.getByText('myOrganizations').closest('a')).toHaveTextContent('3');
        // Questions in a contest of one's own lead straight to them.
        expect(screen.getByText('questionsIn').closest('a')).toHaveAttribute('href', '/contest/tin9?tab=clarifications');
        if (_ === 'desktop') expect(document.getElementById('avatar-waiting')).toHaveTextContent('3');
        unmount();
        locked = 'exam';
        render(menu());
        expect(screen.queryByText('myOrganizations')).toBeNull();
    });

    it('keeps only the settings during an exam mode attempt, for staff too', () => {
        mockUser = { username: 'bob', permissions: ['judge.edit_lesson'], is_staff: true };
        locked = 'exam';
        render(menu());
        expect(screen.getAllByRole(_ === 'desktop' ? 'menuitem' : 'link').filter(e => e.tagName === 'A').map(a => a.getAttribute('href'))).toEqual(['/settings']);
        expect(screen.getByText('logout').closest('button')).toBeDisabled();
        expect(screen.getByText('logoutLocked')).toBeInTheDocument();
    });

    it('keeps the settings and logging out in a strict contest', () => {
        mockUser = { username: 'bob', permissions: ['judge.edit_lesson'], is_staff: true };
        locked = 'contest';
        render(menu());
        expect(screen.getAllByRole(_ === 'desktop' ? 'menuitem' : 'link').filter(e => e.tagName === 'A').map(a => a.getAttribute('href'))).toEqual(['/settings']);
        expect(screen.getByText('logout').closest('button')).toBeEnabled();
        expect(screen.queryByText('logoutLocked')).toBeNull();
    });
});
