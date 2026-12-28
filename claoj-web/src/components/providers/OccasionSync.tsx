'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation'; // next-intl's changes with every page
import { useAuth } from '@/components/providers/AuthProvider';

/**
 * Renders the layout again when this page was made for the other choice about
 * Vietnamese occasions: after signing in or out, after saving the option, or when it
 * was changed on another device. GET /user/me has updated the cookie by then.
 */
export function OccasionSync({ shown }: { shown: boolean }) {
    const { user, loading } = useAuth();
    const router = useRouter();
    // A login answer carries no profile; /user/me follows it.
    const wanted = user ? user.profile?.vietnamese_occasions : false;

    useEffect(() => {
        if (!loading && wanted !== undefined && wanted !== shown) router.refresh();
    }, [loading, wanted, shown, router]);

    return null;
}
