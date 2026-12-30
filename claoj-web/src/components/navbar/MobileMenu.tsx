'use client';

import { useEffect } from 'react';
import { Link, usePathname } from '@/navigation';
import { useAuth } from '@/components/providers/AuthProvider';
import { User, LogOut, Menu, X, Shuffle, Crown, Settings as SettingsIcon, CircleHelp, Route, ScrollText, Timer, MessageCircleQuestion } from 'lucide-react';
import { cn } from '@/lib/utils';
import { CountBadge } from '@/components/ui/CountBadge';
import { useBadges } from '@/lib/badges';
import { useOwnLinks } from './useOwnLinks';
import { motion, AnimatePresence, useReducedMotion } from 'framer-motion';
import { useFocusTrap } from '@/hooks/useFocusTrap';
import { useTranslations } from 'next-intl';
import ThemeToggle from './ThemeToggle';
import { RunningMark } from './RunningMark';
import EffectsToggle from './EffectsToggle';
import LanguageSwitcher from './LanguageSwitcher';
import { canEditExams, canWriteLessons } from '@/lib/permissions';
import { rememberLoginRedirect } from '@/lib/loginRedirect';
import { findActiveKeys, NAV_GROUP_PATH, type NavLink, type RunningKind } from '@/lib/navbar';
import type { Season } from '@/lib/season';

interface MobileMenuProps {
    isOpen: boolean;
    onToggle: () => void;
    links: NavLink[];
    season?: Season | null;
    /** Only the settings, and no logging out during an exam mode attempt. */
    locked?: RunningKind;
}

export default function MobileMenu({ isOpen, onToggle, links, season = null, locked }: MobileMenuProps) {
    const { user, loading, logout } = useAuth();
    const pathname = usePathname();
    const { links: ownLinks } = useOwnLinks(!locked);
    const questions = useBadges(!locked)?.contests ?? [];
    const t = useTranslations('Navbar');
    const reduceMotion = useReducedMotion();
    const activeKeys = findActiveKeys(links, pathname);

    const mobileMenuContainerRef = useFocusTrap({
        isActive: isOpen,
        onEscape: () => onToggle(),
        lockBodyScroll: true,
    });

    // The menu and its toggle are `xl:hidden`. Widen the window past xl with the
    // menu still open and the drawer vanishes while the body scroll lock stays
    // on, with nothing left on screen that could close it. Close it as soon as
    // the breakpoint that hides it starts matching.
    useEffect(() => {
        if (!isOpen) return;
        const mql = window.matchMedia('(min-width: 80rem)');
        const onChange = (e: MediaQueryListEvent) => {
            if (e.matches) onToggle();
        };
        mql.addEventListener('change', onChange);
        return () => mql.removeEventListener('change', onChange);
    }, [isOpen, onToggle]);

    // Drawer slides in from the right; instant when the user prefers reduced motion.
    const drawerTransition = reduceMotion
        ? { duration: 0 }
        : { type: 'spring' as const, stiffness: 320, damping: 34 };

    return (
        <>
            <button
                className="xl:hidden p-2 text-muted-foreground hover:text-foreground"
                onClick={onToggle}
                aria-expanded={isOpen}
                aria-controls="mobile-menu"
                aria-label={isOpen ? t('closeMenu') : t('openMenu')}
                title={isOpen ? t('closeMenu') : t('openMenu')}
            >
                {isOpen ? <X size={24} /> : <Menu size={24} />}
            </button>

            <AnimatePresence>
                {isOpen && (
                    <>
                        {/* Backdrop */}
                        <motion.div
                            className="fixed inset-0 z-[55] bg-black/50 xl:hidden"
                            initial={{ opacity: 0 }}
                            animate={{ opacity: 1 }}
                            exit={{ opacity: 0 }}
                            transition={{ duration: reduceMotion ? 0 : 0.2 }}
                            onClick={onToggle}
                            aria-hidden="true"
                        />

                        {/* Drawer panel */}
                        <motion.div
                            ref={mobileMenuContainerRef}
                            id="mobile-menu"
                            role="navigation"
                            aria-label={t('mobileNavigationMenu')}
                            initial={{ x: '100%' }}
                            animate={{ x: 0 }}
                            exit={{ x: '100%' }}
                            transition={drawerTransition}
                            className="fixed right-0 top-0 z-[60] flex h-[100dvh] w-[85%] max-w-sm flex-col overflow-y-auto border-l border-border bg-card shadow-lg xl:hidden"
                        >
                            {/* Drawer header with its own close control (the navbar toggle
                                sits under the backdrop while the drawer is open). */}
                            <div className="flex h-14 shrink-0 items-center justify-between border-b border-border px-4">
                                <span className="text-lg font-semibold tracking-tight">{t('menu')}</span>
                                <button
                                    onClick={onToggle}
                                    aria-label={t('closeMenu')}
                                    className="-mr-2 p-2 text-muted-foreground hover:text-foreground"
                                >
                                    <X size={24} />
                                </button>
                            </div>

                            <div className="flex flex-col gap-0.5 px-3 py-3">
                                {/* Nav Links: same hierarchy as the DB/v1 tree, children indented */}
                                {links.map((link) => (
                                    <div key={link.key} className="flex flex-col">
                                        {link.href === NAV_GROUP_PATH ? (
                                            <span className="flex h-11 items-center gap-2 px-3 text-base font-semibold text-foreground">
                                                {link.label ?? t(link.tKey ?? link.key)}{link.running && <RunningMark kind={link.running} size={16} />}
                                            </span>
                                        ) : (
                                            <Link prefetch={false}
                                                href={link.href}
                                                onClick={onToggle}
                                                aria-current={activeKeys.has(link.key) ? 'page' : undefined}
                                                className={cn(
                                                    "flex h-11 items-center gap-2 rounded-md px-3 text-base font-semibold transition-colors",
                                                    activeKeys.has(link.key) ? "bg-primary/10 text-primary" : "text-foreground hover:bg-muted"
                                                )}
                                            >
                                                {link.label ?? t(link.tKey ?? link.key)}{link.running && <RunningMark kind={link.running} size={16} />}
                                            </Link>
                                        )}
                                        {link.children?.length ? (
                                            <div className="ml-5 mb-1 flex flex-col border-l border-border pl-2">
                                                {link.children.map((child) => (
                                                    <Link prefetch={false}
                                                        key={child.href}
                                                        href={child.href}
                                                        onClick={onToggle}
                                                        aria-current={activeKeys.has(child.key) ? 'page' : undefined}
                                                        className={cn(
                                                            "flex h-9 items-center gap-2 rounded-md px-3 text-sm font-medium transition-colors",
                                                            activeKeys.has(child.key)
                                                                ? "bg-primary/10 text-primary"
                                                                : "text-muted-foreground hover:bg-muted hover:text-foreground"
                                                        )}
                                                    >
                                                        {child.label ?? t(child.tKey ?? child.key)}{child.running && <RunningMark kind={child.running} size={16} />}
                                                    </Link>
                                                ))}
                                            </div>
                                        ) : null}
                                    </div>
                                ))}
                                {!locked && (<>
                                <Link prefetch={false}
                                    href="/problems/random"
                                    onClick={onToggle}
                                    className={cn(
                                        "flex h-11 items-center gap-2.5 rounded-md px-3 text-base font-semibold transition-colors",
                                        pathname === '/problems/random' ? "bg-primary/10 text-primary" : "text-foreground hover:bg-muted"
                                    )}
                                >
                                    <Shuffle size={18} />
                                    <span>{t('randomProblem')}</span>
                                </Link>

                                {/* Report issue: v2's ticket shortcut (v1 opened the
                                    ticket form from the user area, not the nav row). */}
                                {user && (
                                    <Link prefetch={false}
                                        href="/ticket/create"
                                        onClick={onToggle}
                                        className="flex h-11 items-center gap-2.5 rounded-md px-3 text-base font-semibold text-warning transition-colors hover:bg-muted"
                                    >
                                        <CircleHelp size={18} />
                                        <span>{t('report')}</span>
                                    </Link>
                                )}

                                </>)}
                                <div className="mt-3 flex flex-col gap-3 px-1 pt-4 border-t border-border">
                                    {/* Language Switcher */}
                                    <LanguageSwitcher variant="mobile" />

                                    {/* Theme Toggle */}
                                    <ThemeToggle variant="mobile" />
                                    {season && <EffectsToggle season={season} variant="mobile" />}

                                    {/* Nothing until the session check settles, so a signed-in
                                        visitor never sees Login flash in the drawer. */}
                                    {loading ? null : !user ? (
                                        <div className="grid grid-cols-2 gap-3 mt-1">
                                            <Link prefetch={false}
                                                href="/login"
                                                className="flex items-center justify-center h-11 rounded border border-border font-medium text-muted-foreground hover:bg-muted transition-colors"
                                                onClick={() => {
                                                    rememberLoginRedirect(window.location.pathname);
                                                    onToggle();
                                                }}
                                            >
                                                {t('login')}
                                            </Link>
                                            <Link prefetch={false}
                                                href="/register"
                                                className="flex items-center justify-center h-11 rounded bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-all"
                                                onClick={onToggle}
                                            >
                                                {t('signup')}
                                            </Link>
                                        </div>
                                    ) : (
                                        <div className="flex flex-col gap-2 mt-1">
                                            {!locked && (<>
                                            <Link prefetch={false}
                                                href={`/user/${user.username}`}
                                                className="flex items-center gap-3 px-4 py-3 rounded bg-primary/10 text-primary font-medium"
                                                onClick={onToggle}
                                            >
                                                <User size={20} />
                                                <span data-name>{user.username}</span>
                                            </Link>

                                            {ownLinks.map(({ href, key, Icon, count }) => (
                                                <Link prefetch={false}
                                                    key={key}
                                                    href={href}
                                                    className="flex items-center gap-3 px-4 py-3 rounded bg-muted/50 font-medium"
                                                    onClick={onToggle}
                                                >
                                                    <Icon size={20} />
                                                    <span className="flex-1">{t(key)}</span>
                                                    <CountBadge count={count} label={t('waiting', { count })} />
                                                </Link>
                                            ))}
                                            {questions.map(c => (
                                                <Link prefetch={false}
                                                    key={c.key}
                                                    href={`/contest/${c.key}?tab=clarifications`}
                                                    className="flex items-center gap-3 px-4 py-3 rounded bg-muted/50 font-medium"
                                                    onClick={onToggle}
                                                >
                                                    <MessageCircleQuestion size={20} className="shrink-0" />
                                                    <span className="min-w-0 flex-1 truncate">{t('questionsIn', { contest: c.name })}</span>
                                                    <CountBadge count={c.questions} label={t('waiting', { count: c.questions })} />
                                                </Link>
                                            ))}

                                            {/* Admin Section for Mobile */}
                                            {(user.is_staff || user.is_admin) && (
                                                <div className="space-y-2">
                                                    <Link prefetch={false}
                                                        href="/admin"
                                                        className="flex items-center gap-3 px-4 py-3 rounded bg-warning/15 text-warning font-medium border border-warning/30"
                                                        onClick={onToggle}
                                                    >
                                                        <Crown size={20} />
                                                        <span>{t('adminDashboard')}</span>
                                                    </Link>
                                                    <div className="grid grid-cols-2 gap-2 px-1">
                                                        <Link prefetch={false}
                                                            href="/admin/problems"
                                                            onClick={onToggle}
                                                            className="flex items-center justify-center gap-2 p-3 rounded bg-muted text-xs font-medium text-muted-foreground hover:text-foreground"
                                                        >
                                                            {t('problems')}
                                                        </Link>
                                                        <Link prefetch={false}
                                                            href="/admin/contests"
                                                            onClick={onToggle}
                                                            className="flex items-center justify-center gap-2 p-3 rounded bg-muted text-xs font-medium text-muted-foreground hover:text-foreground"
                                                        >
                                                            {t('contests')}
                                                        </Link>
                                                        <Link prefetch={false}
                                                            href="/admin/users"
                                                            onClick={onToggle}
                                                            className="flex items-center justify-center gap-2 p-3 rounded bg-muted text-xs font-medium text-muted-foreground hover:text-foreground"
                                                        >
                                                            {t('users')}
                                                        </Link>
                                                        <Link prefetch={false}
                                                            href="/admin/tickets"
                                                            onClick={onToggle}
                                                            className="flex items-center justify-center gap-2 p-3 rounded bg-muted text-xs font-medium text-muted-foreground hover:text-foreground"
                                                        >
                                                            {t('tickets')}
                                                        </Link>
                                                    </div>
                                                </div>
                                            )}

                                            {!(user.is_staff || user.is_admin) && canWriteLessons(user) && (
                                                <Link prefetch={false}
                                                    href="/admin/lessons"
                                                    className="flex items-center gap-3 px-4 py-3 rounded bg-muted font-medium"
                                                    onClick={onToggle}
                                                >
                                                    <Route size={20} />
                                                    <span>{t('manageLessons')}</span>
                                                </Link>
                                            )}

                                            {!(user.is_staff || user.is_admin) && canEditExams(user) && (
                                                <Link prefetch={false}
                                                    href="/admin/exams"
                                                    className="flex items-center gap-3 px-4 py-3 rounded bg-muted font-medium"
                                                    onClick={onToggle}
                                                >
                                                    <ScrollText size={20} />
                                                    <span>{t('manageExams')}</span>
                                                </Link>
                                            )}

                                            <Link prefetch={false}
                                                href="/exam-attempts"
                                                className="flex items-center gap-3 px-4 py-3 rounded bg-muted font-medium"
                                                onClick={onToggle}
                                            >
                                                <Timer size={20} />
                                                <span>{t('examAttempts')}</span>
                                            </Link>
                                            </>)}
                                            <Link prefetch={false}
                                                href="/settings"
                                                className="flex items-center gap-3 px-4 py-3 rounded bg-muted font-medium"
                                                onClick={onToggle}
                                            >
                                                <SettingsIcon size={20} />
                                                <span>{t('settings')}</span>
                                            </Link>
                                            <button
                                                onClick={() => { logout(); onToggle(); }}
                                                disabled={locked === 'exam'}
                                                aria-describedby={locked === 'exam' ? 'logout-locked-mobile' : undefined}
                                                className="flex items-center gap-3 px-4 py-3 rounded bg-red-500/10 text-red-400 font-medium text-left disabled:opacity-50"
                                            >
                                                <LogOut size={20} />
                                                <span>{t('logout')}</span>
                                            </button>
                                            {locked === 'exam' && <p id="logout-locked-mobile" className="px-4 text-sm text-muted-foreground">{t('logoutLocked')}</p>}
                                        </div>
                                    )}
                                </div>
                            </div>
                        </motion.div>
                    </>
                )}
            </AnimatePresence>
        </>
    );
}
