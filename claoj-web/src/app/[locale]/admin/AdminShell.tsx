'use client';

import { Suspense, useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { Link, usePathname, useRouter } from '@/navigation';
import { useAuth } from '@/components/providers/AuthProvider';
import { adminBurstApi } from '@/lib/adminApi';
import { cn } from '@/lib/utils';
import { canEditExams, canReview, canWriteLessons, hasPerm } from '@/lib/permissions';
import { useFocusTrap } from '@/hooks/useFocusTrap';
import { useFreshAccess } from '@/hooks/useFreshAccess';
import {
    BarChart3,
    LayoutDashboard,
    Users,
    MailCheck,
    Globe,
    Server,
    Building2,
    FileText,
    Settings,
    Settings2,
    Menu,
    X,
    ScanSearch,
    Shield,
    Ticket,
    MessageSquare,
    Terminal,
    BookOpen,
    Route,
    ScrollText,
    Scale,
    FolderTree,
    Code2,
    Tags,
    History,
    PanelTop,
    Files,
    Shuffle,
    ArrowLeft,
    ChevronRight,
    GraduationCap,
    ClipboardList,
    Lock,
    type LucideIcon,
    Palette,
    Award,
    Zap,
    Snowflake,
    KeyRound,
    HeartHandshake,
    CalendarDays,
    Inbox,
    Lightbulb,
    Sparkles,
} from 'lucide-react';

type NavItem = { href: string; key: string; icon: LucideIcon };

// Grouped the way staff actually work: what is published, who uses it,
// how it is judged, and how the site itself is configured. Who sees which page is
// decided by the API (claoj/auth/admin_pages.go): a new page has to be there too.
const NAV_GROUPS: { key: string; items: NavItem[] }[] = [
    {
        key: 'content',
        items: [
            { href: '/admin/suggestions', key: 'suggestions', icon: Inbox },
            { href: '/admin/problems', key: 'problems', icon: Code2 },
            { href: '/admin/contests', key: 'contests', icon: Globe },
            { href: '/admin/contests/tags', key: 'contestTags', icon: Tags },
            { href: '/admin/taxonomy', key: 'taxonomy', icon: FolderTree },
            { href: '/admin/blog-posts', key: 'blogPosts', icon: BookOpen },
            { href: '/admin/updates', key: 'updates', icon: Sparkles },
            { href: '/admin/lessons', key: 'lessons', icon: Route },
            { href: '/admin/exams', key: 'exams', icon: ScrollText },
            { href: '/admin/licenses', key: 'licenses', icon: Scale },
        ],
    },
    {
        key: 'community',
        items: [
            { href: '/admin/users', key: 'users', icon: Users },
            { href: '/admin/burst-flags', key: 'burstFlags', icon: Zap },
            { href: '/admin/registrations', key: 'registrations', icon: MailCheck },
            { href: '/admin/groups', key: 'groups', icon: Shield },
            { href: '/admin/organizations', key: 'organizations', icon: Building2 },
            { href: '/admin/classes', key: 'classes', icon: GraduationCap },
            { href: '/admin/organization-requests', key: 'organizationRequests', icon: ClipboardList },
            { href: '/admin/tickets', key: 'tickets', icon: Ticket },
            { href: '/admin/comments', key: 'comments', icon: MessageSquare },
            { href: '/admin/comment-locks', key: 'commentLocks', icon: Lock },
            { href: '/admin/achievements', key: 'achievements', icon: Award },
            { href: '/admin/streak-freezes', key: 'streakFreezes', icon: Snowflake },
        ],
    },
    {
        key: 'judging',
        items: [
            { href: '/admin/submissions', key: 'submissions', icon: FileText },
            { href: '/admin/judges', key: 'judges', icon: Server },
            { href: '/admin/languages', key: 'languages', icon: Terminal },
            { href: '/admin/language-limits', key: 'languageLimits', icon: Settings2 },
            { href: '/admin/plagiarism', key: 'moss', icon: ScanSearch },
        ],
    },
    {
        key: 'system',
        items: [
            { href: '/admin/stats', key: 'siteStats', icon: BarChart3 },
            { href: '/admin/navigation-bars', key: 'navigationBars', icon: PanelTop },
            { href: '/admin/flat-pages', key: 'flatPages', icon: Files },
            { href: '/admin/redirects', key: 'redirects', icon: Shuffle },
            { href: '/admin/name-styles', key: 'nameStylesNav', icon: Palette },
            { href: '/admin/site-theme', key: 'siteThemeNav', icon: CalendarDays },
            { href: '/admin/oauth-apps', key: 'oauthApps', icon: KeyRound },
            { href: '/admin/contribution-values', key: 'contributionValues', icon: HeartHandshake },
            { href: '/admin/misc-configs', key: 'miscConfigs', icon: Settings },
            { href: '/admin/audit-logs', key: 'auditLog', icon: History },
        ],
    },
];

const ALL_ITEMS = NAV_GROUPS.flatMap(g => g.items);

export default function AdminLayout({ children }: { children: React.ReactNode }) {
    const t = useTranslations('Admin');
    const pathname = usePathname();
    const router = useRouter();
    const { user, loading } = useAuth();
    const [drawerOpen, setDrawerOpen] = useState(false);
    useFreshAccess();
    const pages = new Set((user?.admin_pages ?? []).map(p => `/admin/${p}`));
    const groups = NAV_GROUPS.map(g => ({ ...g, items: g.items.filter(i => pages.has(i.href)) })).filter(g => g.items.length > 0);
    const { data: burst } = useQuery({
        queryKey: ['admin-burst-flags', 'open'],
        queryFn: async () => (await adminBurstApi.list('open')).data,
        enabled: pages.has('/admin/burst-flags'),
    });
    const burstCount = burst?.open_count;

    // Superuser-inclusive: admins (is_admin === is_superuser) pass without
    // is_staff, matching the backend admin route gate (is_staff OR is_superuser).
    const isStaff = !!(user?.is_staff || user?.is_admin);
    // v1 ProblemCreate / ProblemEdit are site views gated on a permission,
    // not is_staff: problem setters may use the problem pages only.
    const onProblemPages = pathname === '/admin/problems' || pathname.startsWith('/admin/problems/');
    const problemSetter = hasPerm(user, 'judge.add_problem') || hasPerm(user, 'judge.edit_own_problem');
    // Same for v1 CreateContest (add_contest) / EditContest (is_editable_by);
    // contest tags stay admin-only.
    const onContestPages = (pathname === '/admin/contests' || pathname.startsWith('/admin/contests/'))
        && !pathname.startsWith('/admin/contests/tags');
    const contestEditor = pathname === '/admin/contests/create'
        ? hasPerm(user, 'judge.add_contest')
        : hasPerm(user, 'judge.edit_own_contest') || hasPerm(user, 'judge.edit_all_contest');
    // Lesson authors and publishers need not be staff.
    const lessonAuthor = canWriteLessons(user);
    const onLessonPages = pathname === '/admin/lessons' || pathname.startsWith('/admin/lessons/');
    const examEditor = canEditExams(user);
    const onExamPages = pathname === '/admin/exams' || pathname.startsWith('/admin/exams/');
    const reviewer = canReview(user);
    const onReviewPages = pathname === '/admin/suggestions' || pathname.startsWith('/admin/suggestions/')
        || (pathname === '/admin/organizations/create' && hasPerm(user, 'judge.add_organization'));
    // The draft made from a suggestion is open to who suggested it; the backend checks that it is theirs.
    const draftPage = !!user && (/^\/admin\/problems\/(?!create$|import$)[^/]+/.test(pathname) || /^\/admin\/exams\/\d+$/.test(pathname));
    // Contests of an organization are open to its administrators; the backend checks which.
    const contestPage = !!user && /^\/admin\/contests\/(?!(?:create|tags)(?:\/|$))[^/]+/.test(pathname);
    const allowed = isStaff || contestPage || (problemSetter && onProblemPages) || draftPage || (reviewer && onReviewPages) || (contestEditor && onContestPages)
        || (lessonAuthor && onLessonPages) || (examEditor && onExamPages);

    // Somebody who loses the right to a page keeps it on the screen with what they
    // typed; the server refuses to save. Other pages are closed as usual.
    const [open, setOpen] = useState({ path: '', user: 0 });
    if (allowed && user && (open.path !== pathname || open.user !== user.id)) setOpen({ path: pathname, user: user.id });
    const stays = !!user && open.path === pathname && open.user === user.id;

    // On phones the drawer is the whole admin navigation, so it behaves like a
    // dialog: named, closed by Escape, page scroll locked behind it, focus moved
    // in on open and handed back to the toggle on close.
    const drawerRef = useFocusTrap({
        isActive: drawerOpen,
        onEscape: () => setDrawerOpen(false),
        lockBodyScroll: true,
        restoreFocus: true,
    });

    // The drawer is `lg:hidden`, and so is the section bar holding its toggle.
    // Widen the window past lg (an iPad rotated to landscape) and the panel
    // disappears while it is still "open": the body scroll lock stays on with
    // no control left to release it. Close it as soon as the breakpoint that
    // hides it starts matching.
    useEffect(() => {
        if (!drawerOpen) return;
        const mql = window.matchMedia('(min-width: 64rem)');
        const onChange = (e: MediaQueryListEvent) => {
            if (e.matches) setDrawerOpen(false);
        };
        mql.addEventListener('change', onChange);
        return () => mql.removeEventListener('change', onChange);
    }, [drawerOpen]);

    useEffect(() => {
        // Back links on the pages of a draft or of a contest go to lists for staff; others have lists of their own.
        const own: Record<string, string> = { '/admin/problems': '/suggest/mine', '/admin/exams': '/suggest/mine', '/admin/contests': '/contests' };
        if (!loading && !allowed && !stays) router.push((user && own[pathname]) || '/');
    }, [loading, allowed, stays, user, pathname, router]);

    // The most specific match wins so /admin/contests/tags lights up
    // "Contest tags", not "Contests".
    const activeHref = ALL_ITEMS
        .filter(i => pathname === i.href || pathname.startsWith(i.href + '/'))
        .sort((a, b) => b.href.length - a.href.length)[0]?.href
        ?? (pathname === '/admin' ? '/admin' : undefined);

    const activeLabel = ALL_ITEMS.find(i => i.href === activeHref)?.key;

    // Third crumb only for the create/edit/import pages; dynamic segments (codes, keys)
    // stay in the heading, not the breadcrumb.
    const lastSegment = pathname.split('/').filter(Boolean).pop();
    const actionKey = lastSegment === 'create' || lastSegment === 'edit' || lastSegment === 'import' ? lastSegment : undefined;

    if (loading || !(allowed || stays)) {
        return (
            <div className="flex items-center justify-center min-h-[60vh]">
                <div className="animate-spin rounded-full h-10 w-10 border-2 border-muted border-t-primary" />
            </div>
        );
    }

    const navLink = (href: string, label: string, Icon: LucideIcon, badge?: number) => (
        <Link
            key={href}
            href={href}
            onClick={() => setDrawerOpen(false)}
            aria-current={activeHref === href ? 'page' : undefined}
            className={cn(
                // 40px touch target in the phone drawer; the desktop sidebar keeps
                // its current density.
                'flex min-h-10 lg:min-h-0 items-center gap-2.5 px-2.5 py-1.5 rounded-md text-sm transition-colors',
                activeHref === href
                    ? 'bg-primary/10 text-primary font-semibold'
                    : 'text-muted-foreground hover:bg-muted hover:text-foreground'
            )}
        >
            <Icon size={16} className="shrink-0" />
            <span className="truncate">{label}</span>
            {badge ? (
                <span className="ml-auto rounded-full bg-destructive/10 px-1.5 text-xs font-semibold text-destructive tabular-nums">
                    {badge}
                </span>
            ) : null}
        </Link>
    );

    const sidebar = (
        <nav aria-label={t('layout.panelTitle')} className="flex flex-col gap-5 p-4">
            {isStaff && navLink('/admin', t('nav.dashboard'), LayoutDashboard)}
            {!isStaff && reviewer && navLink('/admin/suggestions', t('nav.suggestions'), Inbox)}
            {!isStaff && draftPage && navLink('/suggest/mine', t('nav.mySuggestions'), Lightbulb)}
            {!isStaff && problemSetter && navLink('/admin/problems', t('nav.problems'), Code2)}
            {!isStaff && (hasPerm(user, 'judge.edit_own_contest') || hasPerm(user, 'judge.edit_all_contest')) &&
                navLink('/admin/contests', t('nav.contests'), Globe)}
            {!isStaff && lessonAuthor && navLink('/admin/lessons', t('nav.lessons'), Route)}
            {!isStaff && examEditor && navLink('/admin/exams', t('nav.exams'), ScrollText)}
            {isStaff && groups.map(group => (
                <div key={group.key}>
                    <h2 className="px-2.5 mb-1 text-xs font-semibold text-muted-foreground">
                        {t(`navGroups.${group.key}`)}
                    </h2>
                    <div className="flex flex-col gap-0.5">
                        {group.items.map(item => navLink(
                            item.href, t(`nav.${item.key}`), item.icon, item.key === 'burstFlags' ? burstCount : undefined,
                        ))}
                    </div>
                </div>
            ))}
            <div className="pt-4 border-t text-sm">
                <div className="px-2.5 text-muted-foreground text-xs">{t('layout.loggedInAs')}</div>
                <div className="px-2.5 font-medium truncate">
                    {user!.username}
                    <span className="ml-1.5 text-xs font-normal text-muted-foreground">
                        {isStaff && <>· {user!.is_admin ? t('layout.superAdmin') : t('layout.staff')}</>}
                    </span>
                </div>
                <Link
                    href="/"
                    onClick={() => setDrawerOpen(false)}
                    className="mt-3 flex min-h-10 lg:min-h-0 items-center gap-2 px-2.5 py-1.5 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground transition-colors"
                >
                    <ArrowLeft size={16} />
                    {t('layout.backToSite')}
                </Link>
            </div>
        </nav>
    );

    return (
        <div className="flex min-h-[calc(100vh-4rem)] bg-background">
            {/* Desktop sidebar */}
            <aside className="hidden lg:block w-60 shrink-0 border-r bg-secondary/40">
                {/* The site navbar is 4rem and the layout's <main> adds lg:py-8, so the
                    sidebar rests 6rem from the viewport top. Sticking at top-16 made it
                    jump up 2rem on the first scroll; match the resting offset instead. */}
                <div className="sticky top-24 max-h-[calc(100vh-6rem)] overflow-y-auto">
                    {sidebar}
                </div>
            </aside>

            {/* Mobile drawer */}
            {drawerOpen && (
                <div
                    ref={drawerRef}
                    className="lg:hidden fixed inset-0 z-40"
                    role="dialog"
                    aria-modal="true"
                    aria-label={t('layout.drawerTitle')}
                >
                    {/* Pointer-only backdrop, like the navbar drawer: a plain node keeps it
                        out of the trap's focusable set, so the first focus stop is the
                        first nav link. The keyboard paths are Escape and the toggle. */}
                    <div
                        aria-hidden="true"
                        className="absolute inset-0 bg-black/40"
                        onClick={() => setDrawerOpen(false)}
                    />
                    <aside
                        id="admin-drawer"
                        className="absolute left-0 top-14 bottom-0 w-72 max-w-[85vw] bg-card border-r overflow-y-auto shadow-xl"
                    >
                        {sidebar}
                    </aside>
                </div>
            )}

            <div className="flex-1 min-w-0">
                {/* Mobile section bar, sits under the site navbar */}
                <div className="lg:hidden sticky top-14 z-30 flex items-center gap-2 h-12 px-4 border-b bg-card">
                    <button
                        onClick={() => setDrawerOpen(o => !o)}
                        aria-expanded={drawerOpen}
                        aria-controls="admin-drawer"
                        aria-label={drawerOpen ? t('layout.closeMenu') : t('layout.openMenu')}
                        className="flex min-h-10 min-w-10 -ml-1.5 items-center justify-center rounded-md hover:bg-muted"
                    >
                        {drawerOpen ? <X size={20} /> : <Menu size={20} />}
                    </button>
                    <span className="text-sm font-semibold">{t('layout.panelTitle')}</span>
                    {activeLabel && (
                        <span className="text-sm text-muted-foreground truncate">/ {t(`nav.${activeLabel}`)}</span>
                    )}
                </div>

                {/* A <div>, not <main>: the [locale] layout already has the main
                    landmark (and the skip link targets it), and two of them make the
                    landmark ambiguous. */}
                <div className="mx-auto w-full p-4 lg:p-8">
                    {activeLabel && (
                        <nav
                            aria-label={t('layout.breadcrumb')}
                            className="mb-4 flex items-center gap-1.5 text-xs text-muted-foreground"
                        >
                            <Link
                                href="/admin"
                                className="inline-flex min-h-10 items-center sm:min-h-0 hover:text-foreground transition-colors"
                            >
                                {t('layout.adminLabel')}
                            </Link>
                            <ChevronRight size={12} aria-hidden="true" />
                            {actionKey ? (
                                <>
                                    <Link
                                        href={activeHref!}
                                        className="inline-flex min-h-10 items-center sm:min-h-0 hover:text-foreground transition-colors"
                                    >
                                        {t(`nav.${activeLabel}`)}
                                    </Link>
                                    <ChevronRight size={12} aria-hidden="true" />
                                    <span aria-current="page" className="text-foreground">
                                        {t(`common.${actionKey}`)}
                                    </span>
                                </>
                            ) : (
                                <span aria-current="page" className="text-foreground">
                                    {t(`nav.${activeLabel}`)}
                                </span>
                            )}
                        </nav>
                    )}
                    <Suspense fallback={null}>{children}</Suspense>
                </div>
            </div>
        </div>
    );
}
