'use client';

import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Eligible } from '@/components/suggestions/Eligible';
import { MySuggestions } from '@/components/suggestions/MySuggestions';
import { OrganizationForm } from '@/components/suggestions/OrganizationForm';
import { useAuth } from '@/components/providers/AuthProvider';
import { useRouter } from '@/navigation';

export default function OrganizationRequestContent() {
    const t = useTranslations('Suggest');
    const { user } = useAuth();
    const router = useRouter();
    return (
        <div className="mx-auto max-w-3xl space-y-5 pb-20 lg:mt-4">
            <header className="space-y-1">
                <h1 className="text-2xl font-semibold tracking-tight md:text-3xl">{t('title.organization')}</h1>
                <p className="text-sm text-muted-foreground">{t('organizationIntro')}</p>
            </header>
            <Eligible kind="organization" next="/suggest/organization">
                {(eligibility, username) => <OrganizationForm user={username} eligibility={eligibility} onSent={(id, made) => {
                    if (made) toast.success(t('organizationMade'));
                    router.push(made ? `/organization/${made}` : `/suggest/${id}`);
                }} />}
            </Eligible>
            {user && <MySuggestions />}
        </div>
    );
}
