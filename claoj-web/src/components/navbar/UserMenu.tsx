'use client';

import { Link } from '@/navigation';
import { useTranslations } from 'next-intl';
import { useAuth } from '@/components/providers/AuthProvider';
import { canEditExams, canWriteLessons } from '@/lib/permissions';
import { CountBadge } from '@/components/ui/CountBadge';
import { useBadges } from '@/lib/badges';
import { useOwnLinks } from './useOwnLinks';
import { useNewAchievements } from '@/hooks/useNewAchievements';
import { User, LogOut, ChevronDown, Crown, Settings, Award, Timer, MessageCircleQuestion } from 'lucide-react';
import type { RunningKind } from '@/lib/navbar';
import { cn } from '@/lib/utils';
import { motion, AnimatePresence } from 'framer-motion';
import { useRef, useEffect, useState } from 'react';
import { useReducedMotion } from 'framer-motion';

interface UserMenuProps {
    username: string;
    /** Shown in the toggle; the person icon stands in until it loads or if it fails. */
    avatarUrl?: string;
    isStaff: boolean;
    /** v1 /problems/create needs only judge.add_problem, not is_staff. */
    canAddProblem?: boolean;
    /** Only the settings, and no logging out during an exam mode attempt. */
    locked?: RunningKind;
    isOpen: boolean;
    onToggle: () => void;
    onClose: () => void;
    onLogout: () => void;
    onAdminQuickAccess?: () => void;
}

export default function UserMenu({
    username,
    avatarUrl,
    isStaff,
    canAddProblem,
    locked,
    isOpen,
    onToggle,
    onClose,
    onLogout,
}: UserMenuProps) {
    const t = useTranslations('Navbar');
    const { user } = useAuth();
    const userMenuRef = useRef<HTMLDivElement>(null);
    const reduceMotion = useReducedMotion();
    const newCount = useNewAchievements().data?.count ?? 0;
    // The URL that failed to load, so a new avatar gets its own try.
    const [failedAvatar, setFailedAvatar] = useState<string | null>(null);
    const showAvatar = !!avatarUrl && avatarUrl !== failedAvatar;

    const { links: ownLinks, total } = useOwnLinks(!locked);
    const questions = useBadges(!locked)?.contests ?? [];

    // Click outside to close user menu
    useEffect(() => {
        if (!isOpen) return;

        const handleClickOutside = (e: MouseEvent) => {
            if (userMenuRef.current && !userMenuRef.current.contains(e.target as Node)) {
                onClose();
            }
        };

        document.addEventListener('mousedown', handleClickOutside);
        return () => document.removeEventListener('mousedown', handleClickOutside);
    }, [isOpen, onClose]);

    const handleLogout = () => {
        onLogout();
        onClose();
    };

    return (
        // The ref covers the toggle too: a click on it is not "outside", so it
        // closes the menu instead of closing on mousedown and reopening on click.
        <div ref={userMenuRef} className="relative flex items-center gap-2">
            <button
                onClick={onToggle}
                className="relative flex items-center gap-2 px-3 py-1.5 rounded-full bg-primary/10 text-primary hover:bg-primary/20 transition-all text-sm font-medium"
                aria-expanded={isOpen}
                aria-haspopup="true"
                aria-label={newCount > 0 ? t('newAchievements', { n: newCount }) : undefined}
                aria-describedby={total > 0 ? 'avatar-waiting' : undefined}
            >
                {total > 0 && <span id="avatar-waiting" className="absolute -right-1 -top-1.5"><CountBadge count={total} label={t('waiting', { count: total })} /></span>}
                {newCount > 0 && total === 0 && (
                    <span className="absolute -top-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-warning ring-2 ring-background" aria-hidden />
                )}
                {showAvatar ? (
                    // eslint-disable-next-line @next/next/no-img-element -- remote avatar (Gravatar or upload), 20px
                    <img
                        src={avatarUrl}
                        alt=""
                        width={20}
                        height={20}
                        className="size-5 rounded-full bg-muted object-cover"
                        onError={() => setFailedAvatar(avatarUrl)}
                    />
                ) : (
                    <User size={16} />
                )}
                <span className="hidden 2xl:inline">{username}</span>
                <ChevronDown size={14} className={cn("transition-transform", isOpen && "rotate-180")} />
            </button>

            <AnimatePresence>
                {isOpen && (
                    <motion.div
                        initial={{ opacity: 0, y: 10 }}
                        animate={{ opacity: 1, y: 0 }}
                        exit={{ opacity: 0, y: 10 }}
                        transition={{ duration: reduceMotion ? 0 : 0.15 }}
                        className="absolute right-0 top-full mt-2 w-60 bg-card border rounded-lg shadow-xl py-1 z-50 max-h-[calc(100vh-80px)] overflow-y-auto"
                        role="menu"
                        aria-orientation="vertical"
                    >
                        {!locked && (<>
                        <Link
                            href={`/user/${username}`}
                            className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                            onClick={onClose}
                            role="menuitem"
                        >
                            <User size={16} />
                            <span>{t('profile')}</span>
                        </Link>
                        {newCount > 0 && (
                            <Link
                                href={`/user/${username}?tab=achievements`}
                                className="flex items-center gap-2 px-4 py-2 text-sm font-medium text-amber-600 dark:text-amber-400 bg-warning/10 hover:bg-warning/20 transition-colors"
                                onClick={onClose}
                                role="menuitem"
                            >
                                <Award size={16} />
                                <span>{t('newAchievements', { n: newCount })}</span>
                            </Link>
                        )}
                        <Link
                            href="/exam-attempts"
                            className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                            onClick={onClose}
                            role="menuitem"
                        >
                            <Timer size={16} />
                            <span>{t('examAttempts')}</span>
                        </Link>
                        {ownLinks.map(({ href, key, Icon, count }) => (
                            <Link
                                key={key}
                                href={href}
                                className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                                onClick={onClose}
                                role="menuitem"
                            >
                                <Icon size={16} />
                                <span className="flex-1">{t(key)}</span>
                                <CountBadge count={count} label={t('waiting', { count })} />
                            </Link>
                        ))}
                        {questions.map(c => (
                            <Link
                                key={c.key}
                                href={`/contest/${c.key}?tab=clarifications`}
                                className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                                onClick={onClose}
                                role="menuitem"
                            >
                                <MessageCircleQuestion size={16} className="shrink-0" />
                                <span className="min-w-0 flex-1 truncate">{t('questionsIn', { contest: c.name })}</span>
                                <CountBadge count={c.questions} label={t('waiting', { count: c.questions })} />
                            </Link>
                        ))}
                        {isStaff && (
                            <>
                                <Link
                                    href="/admin"
                                    className="flex items-center gap-2 px-4 py-2 text-sm bg-warning/10 hover:bg-warning/20 transition-colors"
                                    onClick={onClose}
                                    role="menuitem"
                                >
                                    <Crown size={16} className="text-warning" />
                                    <span className="font-semibold text-warning">{t('adminDashboard')}</span>
                                </Link>
                                <div className="px-4 py-1.5 border-t border-border/50">
                                    <p className="text-xs text-muted-foreground font-semibold mb-1.5">{t('quickAccess')}</p>
                                    <div className="flex gap-1.5">
                                        <Link
                                            href="/admin/problems/create"
                                            onClick={onClose}
                                            className="flex-1 px-2 py-1 text-xs bg-muted hover:bg-muted/80 rounded text-center transition-colors"
                                        >
                                            {t('quickAddProblem')}
                                        </Link>
                                        <Link
                                            href="/admin/contests/create"
                                            onClick={onClose}
                                            className="flex-1 px-2 py-1 text-xs bg-muted hover:bg-muted/80 rounded text-center transition-colors"
                                        >
                                            {t('quickAddContest')}
                                        </Link>
                                    </div>
                                </div>
                            </>
                        )}
                        {!isStaff && canAddProblem && (
                            <Link
                                href="/admin/problems/create"
                                className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                                onClick={onClose}
                                role="menuitem"
                            >
                                <span>{t('quickAddProblem')}</span>
                            </Link>
                        )}
                        {!isStaff && canWriteLessons(user) && (
                            <Link
                                href="/admin/lessons"
                                className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                                onClick={onClose}
                                role="menuitem"
                            >
                                <span>{t('manageLessons')}</span>
                            </Link>
                        )}
                        {!isStaff && canEditExams(user) && (
                            <Link
                                href="/admin/exams"
                                className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                                onClick={onClose}
                                role="menuitem"
                            >
                                <span>{t('manageExams')}</span>
                            </Link>
                        )}
                        </>)}
                        <Link
                            href="/settings"
                            className="flex items-center gap-2 px-4 py-2 text-sm hover:bg-muted transition-colors"
                            onClick={onClose}
                            role="menuitem"
                        >
                            <Settings size={16} />
                            <span>{t('editProfile')}</span>
                        </Link>
                        <hr className="my-1 border-border" />
                        <button
                            onClick={handleLogout}
                            disabled={locked === 'exam'}
                            aria-describedby={locked === 'exam' ? 'logout-locked' : undefined}
                            className="w-full flex items-center gap-2 px-4 py-2 text-sm text-red-400 hover:bg-red-500/10 transition-colors disabled:pointer-events-none disabled:opacity-50"
                            role="menuitem"
                        >
                            <LogOut size={16} />
                            <span>{t('logout')}</span>
                        </button>
                        {locked === 'exam' && <p id="logout-locked" className="px-4 pb-2 text-xs text-muted-foreground">{t('logoutLocked')}</p>}
                    </motion.div>
                )}
            </AnimatePresence>
        </div>
    );
}
