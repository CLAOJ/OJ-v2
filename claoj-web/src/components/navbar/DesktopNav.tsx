'use client';

import { Link, usePathname } from '@/navigation';
import { useTranslations } from 'next-intl';
import { ChevronDown, Shuffle } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { cn } from '@/lib/utils';
import { findActiveKeys, NAV_GROUP_PATH, type NavLink } from '@/lib/navbar';
import { RunningMark } from './RunningMark';

interface DesktopNavProps {
    links: NavLink[];
    /** In an exam mode attempt or a strict contest: no random problem. */
    locked?: boolean;
}

export default function DesktopNav({ links, locked = false }: DesktopNavProps) {
    const pathname = usePathname();
    const t = useTranslations('Navbar');
    // v1 marks the first matching row plus its ancestors, so a parent reads as
    // active when the current page is one of its children.
    const activeKeys = findActiveKeys(links, pathname);
    const [openKey, setOpenKey] = useState<string | null>(null);
    const navRef = useRef<HTMLElement>(null);

    // Outside click closes the dropdown; Escape closes and returns focus to
    // the toggle that opened it.
    useEffect(() => {
        if (openKey === null) return;
        const handlePointerDown = (event: MouseEvent) => {
            if (navRef.current && !navRef.current.contains(event.target as Node)) {
                setOpenKey(null);
            }
        };
        document.addEventListener('mousedown', handlePointerDown);
        return () => document.removeEventListener('mousedown', handlePointerDown);
    }, [openKey]);

    const handleKeyDown = (event: React.KeyboardEvent) => {
        if (event.key !== 'Escape' || openKey === null) return;
        const toggle = navRef.current?.querySelector<HTMLElement>('[aria-expanded="true"]');
        setOpenKey(null);
        toggle?.focus();
    };

    return (
        <nav
            ref={navRef}
            className="hidden xl:flex items-center gap-1"
            aria-label={t('mainNavigation')}
            onKeyDown={handleKeyDown}
        >
            <span className="text-muted-foreground/50 mx-1">|</span>
            {links.map((link) => {
                const active = activeKeys.has(link.key);
                const hasChildren = !!link.children?.length;
                const open = openKey === link.key;
                const label = link.label ?? t(link.tKey ?? link.key);
                const isGroup = link.href === NAV_GROUP_PATH;
                const linkClass = cn(
                    "whitespace-nowrap px-2 2xl:px-3 py-2 text-sm font-medium transition-colors rounded",
                    active
                        ? "text-primary bg-muted/50"
                        : "text-muted-foreground hover:text-foreground hover:bg-accent/10"
                );
                // Hover has already opened the menu for a mouse, so a mouse
                // click must not close it again; keyboard and touch toggle.
                const toggle = (event: React.MouseEvent) => {
                    const byMouse = (event.nativeEvent as PointerEvent).pointerType === 'mouse';
                    setOpenKey(open && !byMouse ? null : link.key);
                };

                return (
                    <div
                        key={link.key}
                        className="relative"
                        // v1 opens the submenu on hover; the toggle below covers
                        // click and keyboard.
                        onPointerEnter={(e) => e.pointerType === 'mouse' && hasChildren && setOpenKey(link.key)}
                        onPointerLeave={(e) => e.pointerType === 'mouse' && setOpenKey((current) => (current === link.key ? null : current))}
                    >
                        <div className="flex items-center">
                            {!isGroup && (
                                <Link prefetch={false}
                                    href={link.href}
                                    aria-current={active ? 'page' : undefined}
                                    className={cn(linkClass, link.running && 'inline-flex items-center gap-1.5')}
                                >
                                    {label}
                                    {link.running && <RunningMark kind={link.running} />}
                                </Link>
                            )}
                            {hasChildren && (
                                <button
                                    type="button"
                                    onClick={toggle}
                                    aria-expanded={open}
                                    aria-haspopup="true"
                                    aria-controls={`nav-menu-${link.key}`}
                                    aria-label={isGroup ? undefined : label}
                                    className={isGroup
                                        ? cn(linkClass, "flex items-center gap-1")
                                        : "p-1 text-muted-foreground hover:text-foreground rounded transition-colors"}
                                >
                                    {isGroup && label}
                                    {isGroup && link.running && <RunningMark kind={link.running} />}
                                    <ChevronDown size={12} className={cn("transition-transform", open && "rotate-180")} />
                                </button>
                            )}
                        </div>

                        {hasChildren && open && (
                            <div
                                id={`nav-menu-${link.key}`}
                                className="absolute left-0 top-full min-w-48 rounded border bg-card shadow-xl py-1 z-50"
                            >
                                {link.children!.map((child) => {
                                    const childActive = activeKeys.has(child.key);
                                    return (
                                        <Link prefetch={false}
                                            key={child.href}
                                            href={child.href}
                                            onClick={() => setOpenKey(null)}
                                            aria-current={childActive ? 'page' : undefined}
                                            className={cn(
                                                "flex items-center gap-1.5 whitespace-nowrap px-4 py-2 text-sm transition-colors",
                                                childActive
                                                    ? "text-primary bg-muted/50"
                                                    : "text-muted-foreground hover:text-foreground hover:bg-muted"
                                            )}
                                        >
                                            {child.label ?? t(child.tKey ?? child.key)}
                                            {child.running && <RunningMark kind={child.running} />}
                                        </Link>
                                    );
                                })}
                            </div>
                        )}
                    </div>
                );
            })}
            {!locked && <Link prefetch={false}
                href="/problems/random"
                className={cn(
                    "px-3 py-2 text-sm font-medium transition-colors rounded flex items-center gap-1",
                    pathname === '/problems/random'
                        ? "text-primary bg-muted/50"
                        : "text-muted-foreground hover:text-foreground hover:bg-accent/10"
                )}
                title={t('randomProblem')}
            >
                <Shuffle size={14} />
            </Link>}
        </nav>
    );
}