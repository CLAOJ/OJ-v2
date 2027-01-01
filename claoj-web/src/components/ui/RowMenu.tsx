'use client';

import { useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { MoreHorizontal, type LucideIcon } from 'lucide-react';
import { Link } from '@/navigation';
import { cn } from '@/lib/utils';

export interface RowMenuItem {
    label: string;
    Icon: LucideIcon;
    href?: string;
    onSelect?: () => void;
    disabled?: boolean;
    /** Set apart at the end, in red. */
    danger?: boolean;
}

const WIDTH = 240;

/** The less common actions of a table row, each with its name. Drawn over the page, so the table cannot cut it off. */
export function RowMenu({ label, items, text }: { label: string; items: RowMenuItem[]; /** Shows the label beside the icon. */ text?: boolean }) {
    const [at, setAt] = useState<React.CSSProperties | null>(null);
    const button = useRef<HTMLButtonElement>(null);
    const menu = useRef<HTMLDivElement>(null);
    const id = useId();

    const open = () => {
        const r = button.current!.getBoundingClientRect();
        const left = Math.max(8, Math.min(r.right - WIDTH, window.innerWidth - WIDTH - 8));
        // Opens upwards near the bottom of the window.
        setAt(r.bottom + items.length * 44 + 24 > window.innerHeight && r.top > window.innerHeight / 2
            ? { left, bottom: window.innerHeight - r.top + 4 }
            : { left, top: r.bottom + 4 });
    };
    const close = (refocus = true) => {
        setAt(null);
        if (refocus) button.current?.focus();
    };

    useEffect(() => {
        if (!at) return;
        menu.current?.querySelector<HTMLElement>('[role=menuitem]:not([disabled])')?.focus({ preventScroll: true });
        const outside = (e: Event) => {
            const target = e.target as Node;
            if (!menu.current?.contains(target) && !button.current?.contains(target)) setAt(null);
        };
        const gone = () => setAt(null);
        document.addEventListener('pointerdown', outside);
        window.addEventListener('scroll', outside, true);
        window.addEventListener('resize', gone);
        return () => {
            document.removeEventListener('pointerdown', outside);
            window.removeEventListener('scroll', outside, true);
            window.removeEventListener('resize', gone);
        };
    }, [at]);

    const onKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'Escape' || e.key === 'Tab') {
            e.preventDefault();
            close();
            return;
        }
        const entries = [...(menu.current?.querySelectorAll<HTMLElement>('[role=menuitem]:not([disabled])') ?? [])];
        const now = entries.indexOf(document.activeElement as HTMLElement);
        const next = { ArrowDown: now + 1, ArrowUp: now - 1 + entries.length, Home: 0, End: entries.length - 1 }[e.key];
        if (next === undefined) return;
        e.preventDefault();
        entries[next % entries.length]?.focus();
    };

    const ordered = [...items.filter(i => !i.danger), ...items.filter(i => i.danger)];
    const firstDanger = ordered.findIndex(i => i.danger);
    if (items.length === 0) return null;

    return (
        <>
            <button
                ref={button}
                type="button"
                onClick={() => (at ? close() : open())}
                aria-haspopup="menu"
                aria-expanded={!!at}
                aria-controls={at ? id : undefined}
                aria-label={label}
                title={label}
                className={cn('inline-flex min-h-10 min-w-10 items-center justify-center rounded-lg transition-colors hover:bg-muted',
                    text ? 'gap-2 border px-3 text-sm font-medium' : 'text-muted-foreground hover:text-foreground sm:min-h-8 sm:min-w-8')}
            >
                <MoreHorizontal size={18} aria-hidden />{text && label}
            </button>
            {at && createPortal(
                <div
                    ref={menu}
                    id={id}
                    role="menu"
                    aria-label={label}
                    onKeyDown={onKeyDown}
                    style={{ ...at, width: WIDTH }}
                    className="fixed z-50 rounded-lg border bg-card py-1 text-left shadow-xl"
                >
                    {ordered.map((item, i) => {
                        const className = cn(
                            'flex min-h-11 w-full items-center gap-2.5 px-4 py-2 text-left text-sm transition-colors hover:bg-muted focus:bg-muted focus:outline-none disabled:opacity-50',
                            item.danger && 'text-destructive',
                            i === firstDanger && i > 0 && 'mt-1 border-t pt-2',
                        );
                        const content = <><item.Icon size={16} className="shrink-0" aria-hidden />{item.label}</>;
                        return item.href
                            ? <Link key={item.label} href={item.href} role="menuitem" tabIndex={-1} className={className} onClick={() => close(false)}>{content}</Link>
                            // Focus goes back first: a dialog that the action opens returns it there.
                            : <button key={item.label} type="button" role="menuitem" tabIndex={-1} disabled={item.disabled} className={className} onClick={() => { close(); item.onSelect?.(); }}>{content}</button>;
                    })}
                </div>,
                document.body,
            )}
        </>
    );
}
