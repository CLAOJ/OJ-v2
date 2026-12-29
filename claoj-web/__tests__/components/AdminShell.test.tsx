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

// The real provider talks to /auth/me; the shell only needs an allowed session.
// No permissions, so the burst-flags query stays disabled and no API is called.
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({
        user: (globalThis as any).__mockAdminUser
            ?? { id: 1, username: 'alice', is_admin: true, is_staff: true, is_superuser: false },
        loading: false,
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

describe.each([
    ['judge.edit_lesson', '/admin/lessons'], ['judge.publish_lesson', '/admin/lessons'],
    ['judge.edit_exam', '/admin/exams'], ['judge.publish_exam', '/admin/exams'],
])('AdminLayout for a non-staff holder of %s', (perm, page) => {
    const g = globalThis as any;
    const push = jest.fn();
    beforeEach(() => {
        push.mockClear();
        g.__mockAdminPush = push;
        g.__mockAdminUser = { id: 2, username: 'bob', is_admin: false, is_staff: false, permissions: [perm] };
    });
    afterEach(() => {
        delete g.__mockAdminUser;
        delete g.__mockAdminPush;
        delete g.__mockAdminPathname;
    });

    it('opens the pages for it and links to them', () => {
        g.__mockAdminPathname = page;
        renderShell();

        expect(screen.getByText('admin body')).toBeInTheDocument();
        expect(screen.getByRole('link', { current: 'page' })).toHaveAttribute('href', page);
        expect(push).not.toHaveBeenCalled();
    });

    it('stays out of the rest of the admin', () => {
        g.__mockAdminPathname = '/admin/users';
        renderShell();

        expect(screen.queryByText('admin body')).toBeNull();
        expect(push).toHaveBeenCalledWith('/');
    });
});
