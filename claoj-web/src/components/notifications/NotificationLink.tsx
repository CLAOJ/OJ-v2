'use client';

import Link from 'next/link';
import { useQueryClient } from '@tanstack/react-query';

/** The link of a notification. To the page one is on, it only moves to the comment. */
export function NotificationLink({ href, onOpen, children }: { href: string; onOpen: () => void; children: React.ReactNode }) {
    const queryClient = useQueryClient();
    const [path, hash] = href.split('#');
    return (
        <Link
            href={href}
            className="block"
            onClick={event => {
                onOpen();
                if (!hash) return;
                queryClient.invalidateQueries({ queryKey: ['comments'] });
                if (path !== window.location.pathname || event.metaKey || event.ctrlKey || event.shiftKey) return;
                event.preventDefault();
                // Twice the same comment has to be noticed too.
                if (window.location.hash === `#${hash}`) window.dispatchEvent(new Event('hashchange'));
                else window.location.hash = hash;
            }}
        >
            {children}
        </Link>
    );
}

const ICONS: Record<string, string> = {
    submission: '📝', contest: '🏆', ticket: '🎫', suggestion: '💡', organization: '🏫', post: '📰', comment: '💬', update: '✨',
};

export const notificationIcon = (type: string) => ICONS[type] ?? '📢';
