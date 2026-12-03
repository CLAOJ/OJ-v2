'use client';

import { useEffect } from 'react';
import { getApiUrl } from '@/lib/api';

// The backend sends expired browser navigations to API-served HTML (plagiarism
// and burst reports) here: refresh the session, then go straight back.
export default function RenewPage() {
    useEffect(() => {
        const next = new URLSearchParams(window.location.search).get('next') ?? '';
        // Same-origin API paths only: no open redirect.
        const ok = next.startsWith('/api/') && !next.includes('//');
        fetch(`${getApiUrl()}/auth/refresh`, { method: 'POST', credentials: 'include' })
            .then(res => {
                // 409 = another tab just rotated the token; its cookie is already set.
                window.location.replace(ok && (res.ok || res.status === 409) ? next : '/login');
            })
            .catch(() => window.location.replace('/login'));
    }, []);
    return <p className="p-8 text-center text-muted-foreground">…</p>;
}
