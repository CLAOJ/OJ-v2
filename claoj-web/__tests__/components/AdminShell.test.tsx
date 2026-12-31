import { createElement } from 'react';
import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import AdminLayout from '@/app/[locale]/admin/AdminShell';

// Resolve keys from the real en.json, so the tests check the words staff see.
jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string): string | undefined => {
        let node: any = messages;
        for (const k of path.split('.')) node = node?.[k];
        return typeof node === 'string' ? node : undefined;
    };
    const useTranslations = (ns?: string) => {
        const full = (key: string) => (ns ? `${ns}.${key}` : key);
        const t = (key: string, values?: Record<string, string | number>) => {
            const s = get(full(key)) ?? full(key);
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return {
        useTranslations,
        useLocale: () => 'en',
        NextIntlClientProvider: ({ children }: any) => children,
    };
});

jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    // Lets a test render a nested admin route so the breadcrumb appears.
    usePathname: () => (globalThis as any).__mockAdminPathname ?? '/admin',
    useRouter: () => ({
        push: (href: string) => (globalThis as any).__mockAdminPush?.(href),
        replace: jest.fn(),
        prefetch: jest.fn(),
    }),
}));

const mockRecheck = jest.fn();
const mockBursts = jest.fn();
jest.mock('@/lib/adminApi', () => ({ adminBurstApi: { list: (...a: unknown[]) => mockBursts(...a) } }));

// The real provider talks to /auth/me; the shell only needs an allowed session.
// No permissions, so the burst-flags query stays disabled and no API is called.
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({
        user: (globalThis as any).__mockAdminUser
            ?? { id: 1, username: 'alice', is_admin: true, is_staff: true, is_superuser: false, admin_pages: ['problems', 'users'] },
        loading: (globalThis as any).__mockAdminLoading ?? false,
        recheck: mockRecheck,
    }),
}));

function renderShell() {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<AdminLayout><div>admin body</div></AdminLayout>, {
        wrapper: ({ children }: { children: React.ReactNode }) => (
            <QueryClientProvider client={client}>{children}</QueryClientProvider>
        ),
    });
}

describe('AdminLayout desktop layout', () => {
    it('leaves the layout as the only main landmark', () => {
        // The [locale] layout renders <main id="main-content"> and the skip link
        // targets it; a second <main> in the shell makes the landmark ambiguous.
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
        render(
            <main id="main-content">
                <AdminLayout><div>admin body</div></AdminLayout>
            </main>,
            { wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider> },
        );

        const mains = screen.getAllByRole('main');
        expect(mains).toHaveLength(1);
        expect(mains[0].id).toBe('main-content');
        // Nothing inside the shell claims the landmark either.
        expect(document.querySelectorAll('main')).toHaveLength(1);
    });

    it('centres the content column without a width cap', () => {
        renderShell();

        const wrapper = screen.getByText('admin body').parentElement!;
        expect(wrapper.tagName).toBe('DIV');
        // The shell must centre its column: without mx-auto the block is pinned
        // left above the width the parent leaves free.
        expect(wrapper.className).toContain('mx-auto');
        expect(wrapper.className).toContain('w-full');
        // The parent <main> is `container` (1536px) and the sidebar takes its
        // share, so the column never reaches a cap: no max-w- class here.
        expect(wrapper.className).not.toContain('max-w-');
    });
});

describe('AdminLayout drawer (phones)', () => {
    // setup.ts stubs matchMedia for every test; this file swaps in a stub that
    // keeps its listeners so a breakpoint change can be fired by hand.
    const matchMediaMock = window.matchMedia as jest.Mock;
    const setupImpl = matchMediaMock.getMockImplementation()!;

    beforeEach(() => {
        document.body.style.overflow = '';
    });

    afterEach(() => {
        matchMediaMock.mockImplementation(setupImpl);
    });

    it('closes on Escape and returns focus to the toggle', async () => {
        renderShell();
        const toggle = screen.getByLabelText('Open admin menu');
        // The user is on the toggle when they open the drawer; the trap records
        // it so it can hand focus back on close.
        toggle.focus();

        await userEvent.click(toggle);

        const dialog = screen.getByRole('dialog');
        expect(dialog).toHaveAccessibleName('Admin menu');
        expect(document.body.style.overflow).toBe('hidden');

        // Focus moves into the drawer once the DOM has settled: the first stop is
        // the first nav link inside the panel, not the backdrop.
        await waitFor(() => expect(document.activeElement).toBe(dialog.querySelector('a')));
        expect(document.getElementById('admin-drawer')!.contains(document.activeElement)).toBe(true);

        // Shift+Tab from the first link wraps to the last one, not onto the backdrop.
        await userEvent.keyboard('{Shift>}{Tab}{/Shift}');
        const links = [...document.getElementById('admin-drawer')!.querySelectorAll('a')];
        expect(document.activeElement).toBe(links[links.length - 1]);

        await userEvent.keyboard('{Escape}');

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(toggle).toHaveFocus();
        expect(document.body.style.overflow).toBe('');
    });

    it('sits under the phone navbar and gives 40px touch targets', async () => {
        renderShell();

        const toggle = screen.getByLabelText('Open admin menu');
        // Navbar is h-14 on phones: both the drawer and the sticky section bar
        // must start at 3.5rem, and the toggle must be >=40px.
        expect(toggle.parentElement!.className).toContain('top-14');
        expect(toggle.className).toContain('min-h-10');
        expect(toggle.className).toContain('min-w-10');
        // The desktop sidebar rests 6rem down (4rem navbar + the layout's lg:py-8)
        // and sticks at that same offset, so it no longer jumps on first scroll.
        expect(screen.getByRole('navigation', { name: 'Admin Panel' }).parentElement!.className)
            .toContain('top-24');

        await userEvent.click(toggle);

        const drawer = document.getElementById('admin-drawer')!;
        expect(drawer.className).toContain('top-14');
        expect(drawer.querySelector('a')!.className).toContain('min-h-10');
    });

    it('gives the breadcrumb links a 40px phone target', () => {
        (globalThis as any).__mockAdminPathname = '/admin/problems/create';
        try {
            renderShell();

            const crumbs = screen.getByRole('navigation', { name: 'Breadcrumb' });
            const links = crumbs.querySelectorAll('a');
            // "Admin" and "Problems"; the third crumb is plain text.
            expect(links).toHaveLength(2);
            for (const link of links) {
                expect(link.className).toContain('inline-flex');
                expect(link.className).toContain('items-center');
                expect(link.className).toContain('min-h-10');
                // Desktop keeps the 16px crumb row.
                expect(link.className).toContain('sm:min-h-0');
            }
        } finally {
            delete (globalThis as any).__mockAdminPathname;
        }
    });

    it('closes the drawer and releases page scroll when the viewport passes lg', async () => {
        const listeners: ((e: MediaQueryListEvent) => void)[] = [];
        const removeListener = jest.fn();
        matchMediaMock.mockImplementation((query: string) => ({
            matches: false,
            media: query,
            onchange: null,
            addEventListener: (_: string, cb: (e: MediaQueryListEvent) => void) => { listeners.push(cb); },
            removeEventListener: (_: string, cb: (e: MediaQueryListEvent) => void) => { removeListener(cb); },
            addListener: jest.fn(),
            removeListener: jest.fn(),
            dispatchEvent: jest.fn(),
        }));

        renderShell();
        const toggle = screen.getByLabelText('Open admin menu');
        await userEvent.click(toggle);
        expect(document.body.style.overflow).toBe('hidden');

        // The drawer is `lg:hidden`, i.e. Tailwind's 64rem.
        expect(matchMediaMock).toHaveBeenCalledWith('(min-width: 64rem)');
        expect(listeners).toHaveLength(1);

        // Tablet rotated to landscape: the panel is gone but still "open", and
        // the toggle that could close it is behind `lg:hidden` too.
        await act(async () => {
            listeners.forEach((listener) => listener({ matches: true } as MediaQueryListEvent));
        });

        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(document.body.style.overflow).toBe('');
        // The listener goes away with the open state.
        expect(removeListener).toHaveBeenCalledTimes(1);
    });
});

describe('AdminLayout for somebody with a single right', () => {
    const g = globalThis as any;
    const push = jest.fn();
    beforeEach(() => {
        push.mockClear();
        g.__mockAdminPush = push;
    });
    afterEach(() => {
        delete g.__mockAdminUser;
        delete g.__mockAdminPush;
        delete g.__mockAdminPathname;
    });

    const as = (user: object) => { g.__mockAdminUser = { id: 2, username: 'bob', is_admin: false, is_staff: false, permissions: [], ...user }; };

    it('opens the page for it and links to it', () => {
        as({ is_staff: true, admin_pages: ['lessons'] });
        g.__mockAdminPathname = '/admin/lessons';
        renderShell();
        expect(screen.getByText('admin body')).toBeInTheDocument();
        expect(screen.getByRole('link', { current: 'page' })).toHaveAttribute('href', '/admin/lessons');
        expect(push).not.toHaveBeenCalled();
    });

    // Who may only create has no page in the menu, just the form.
    it.each([
        ['judge.add_problem', '/admin/problems/create', true], ['judge.add_problem', '/admin/problems/import', true],
        ['judge.add_contest', '/admin/contests/create', true],
        ['judge.add_problem', '/admin/contests/create', false], ['judge.add_problem', '/admin/users', false],
        ['judge.edit_lesson', '/admin/lessons', false],
    ])('%s without admin pages at %s: opens %s', (perm, page, opens) => {
        as({ permissions: [perm], admin_pages: [] });
        g.__mockAdminPathname = page;
        renderShell();
        expect(!!screen.queryByText('admin body')).toBe(opens);
        expect(push.mock.calls).toEqual(opens ? [] : [['/']]);
    });
});

describe('AdminLayout menu', () => {
    const g = globalThis as any;
    const as = (user: object) => { g.__mockAdminUser = { id: 3, username: 'cat', is_admin: false, is_staff: true, permissions: [], ...user }; };
    const menu = () => screen.getByRole('navigation', { name: 'Admin Panel' });
    const links = () => [...menu().querySelectorAll('a')].map(a => a.getAttribute('href')).filter(h => h !== '/');
    const push = jest.fn();
    beforeEach(() => {
        jest.clearAllMocks();
        g.__mockAdminPush = push;
        mockBursts.mockResolvedValue({ data: { open_count: 4 } });
    });
    afterEach(() => { for (const k of ['User', 'Push', 'Pathname', 'Loading']) delete g[`__mockAdmin${k}`]; });

    it('has the overview and the pages that the server names, without empty headings', () => {
        as({ admin_pages: ['languages'], permissions: ['judge.view_language'] });
        renderShell();
        expect(links()).toEqual(['/admin', '/admin/languages']);
        expect([...menu().querySelectorAll('h2')].map(h => h.textContent)).toEqual(['Judging']);
        expect(mockBursts).not.toHaveBeenCalled();
    });

    it('stays closed without any page, whatever is_staff says', () => {
        as({ admin_pages: [] });
        renderShell();
        expect(screen.queryByText('admin body')).toBeNull();
        expect(push).toHaveBeenCalledWith('/');
    });

    it('asks for the open reports only for those who see the page', async () => {
        as({ admin_pages: ['burst-flags'] });
        renderShell();
        expect(await screen.findByText('4')).toBeInTheDocument();
    });

    it('asks for the rights again on another page, back in the tab, after a refusal and in time', () => {
        jest.useFakeTimers();
        as({ admin_pages: [] });
        const { rerender } = renderShell();
        const since = () => { const n = mockRecheck.mock.calls.length; mockRecheck.mockClear(); return n; };
        expect(since()).toBe(1);
        g.__mockAdminPathname = '/admin/users';
        rerender(<AdminLayout><div>admin body</div></AdminLayout>);
        expect(since()).toBe(1);
        act(() => { document.dispatchEvent(new Event('visibilitychange')); });
        expect(since()).toBe(1);
        act(() => { for (let i = 0; i < 3; i++) window.dispatchEvent(new Event('permission-refused')); });
        expect(since()).toBe(1);
        act(() => { jest.advanceTimersByTime(60_000); });
        expect(since()).toBe(1);
        jest.useRealTimers();
    });

    it('leaves the first request of a full load to the provider', () => {
        g.__mockAdminLoading = true;
        as({ admin_pages: [] });
        const { rerender } = renderShell();
        expect(mockRecheck).not.toHaveBeenCalled();
        g.__mockAdminPathname = '/admin/users';
        rerender(<AdminLayout><div>admin body</div></AdminLayout>);
        expect(mockRecheck).toHaveBeenCalledTimes(1);
    });

    it('keeps a page and what was typed there when the right to it is lost, and opens no other', () => {
        g.__mockAdminPathname = '/admin/tickets';
        as({ admin_pages: ['tickets'] });
        const page = (key = 1) => <AdminLayout><input key={key} aria-label="reply" /></AdminLayout>;
        const client = new QueryClient();
        const { rerender } = render(page(), { wrapper: ({ children }) => <QueryClientProvider client={client}>{children}</QueryClientProvider> });
        const input = screen.getByLabelText('reply');
        (input as HTMLInputElement).value = 'half a sentence';
        as({ is_staff: false });
        rerender(page());
        expect(screen.getByLabelText('reply')).toBe(input);
        expect(links()).toEqual([]);
        expect(push).not.toHaveBeenCalled();

        g.__mockAdminPathname = '/admin/users';
        rerender(page());
        expect(screen.queryByLabelText('reply')).toBeNull();
        expect(push).toHaveBeenCalledWith('/');
    });
});
