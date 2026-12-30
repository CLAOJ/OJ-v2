'use client';

import { useEffect } from 'react';
import { useAuth } from '@/components/providers/AuthProvider';
import { Skeleton } from '@/components/ui/Skeleton';
import { hasPerm } from '@/lib/permissions';
import { useRouter } from '@/navigation';

/** The old address: who may create organizations does it in the admin area, everyone else asks for one. */
export default function CreateOrganizationPage() {
    const router = useRouter();
    const { user, loading } = useAuth();
    useEffect(() => {
        if (!loading) router.replace(hasPerm(user, 'judge.add_organization') ? '/admin/organizations/create' : '/suggest/organization');
    }, [user, loading, router]);
    return <div className="mx-auto max-w-3xl p-4"><Skeleton className="h-96 w-full" /></div>;
}
