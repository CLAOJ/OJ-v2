'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQueryClient } from '@tanstack/react-query';
import { FilePlus } from 'lucide-react';
import { toast } from 'sonner';
import { RightForm } from '@/components/suggestions/RightForm';
import { Button } from '@/components/ui/Button';
import { formatDate } from '@/lib/date';
import type { OrganizationDetail } from '@/types';
import { Link } from '@/navigation';

/** For the administrators of an organization that may not create problems: ask for it, or how far that is. */
export function ProblemRight({ organization, open: openAtFirst = false }: { organization: OrganizationDetail; open?: boolean }) {
    const t = useTranslations('Organization');
    const queryClient = useQueryClient();
    const [open, setOpen] = useState(openAtFirst);
    const rights = organization.viewer_rights;
    if (!organization.viewer_is_admin || !rights || rights.problems) return null;
    const sent = () => {
        setOpen(false);
        toast.success(t('right.sent'));
        queryClient.invalidateQueries({ queryKey: ['organization'] });
        queryClient.invalidateQueries({ queryKey: ['my-suggestions'] });
    };
    return (
        <section aria-labelledby="problem-right" className="space-y-3 rounded-md border bg-card p-4 text-sm">
            <h2 id="problem-right" className="flex items-center gap-2 font-semibold"><FilePlus size={18} aria-hidden className="text-primary" />{t('right.title')}</h2>
            <p className="text-muted-foreground">{t('right.text')}</p>
            {rights.request ? (
                <p>
                    {t('right.waiting')}{' '}
                    {rights.request_mine && <Link href={`/suggest/${rights.request}`} className="font-medium text-primary underline underline-offset-4">{t('right.view')}</Link>}
                </p>
            ) : rights.again ? <p>{t('right.again', { until: formatDate(rights.again, 'long') })}</p>
                : open ? <RightForm organizationId={organization.id} onSent={sent} />
                    : <Button type="button" variant="outline" onClick={() => setOpen(true)}>{t('right.ask')}</Button>}
        </section>
    );
}
