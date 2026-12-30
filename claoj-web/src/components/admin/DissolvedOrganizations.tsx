'use client';

import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Undo2 } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { formatDate } from '@/lib/date';
import { organizationApi, organizationError, type Dissolved } from '@/lib/organizations';
import { hasPerm } from '@/lib/permissions';

/** Organizations that were dissolved and can still be restored. */
export function DissolvedOrganizations() {
    const t = useTranslations('Admin.organizations.dissolved');
    const tOrg = useTranslations('Organization');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { user } = useAuth();
    const { data } = useQuery({
        queryKey: ['dissolved-organizations'],
        queryFn: organizationApi.dissolved,
        enabled: hasPerm(user, 'judge.edit_all_organization'),
        staleTime: 0,
    });
    const restore = useMutation({
        mutationFn: (o: Dissolved) => organizationApi.restore(o.id),
        onSuccess: (r, o) => (r.without_admin ? toast.warning(t('withoutAdmin', { name: o.name }), { duration: 15_000 }) : toast.success(t('restored', { name: o.name }))),
        onError: error => toast.error(organizationError(error, tOrg, t('failed'))),
        onSettled: () => {
            queryClient.invalidateQueries({ queryKey: ['dissolved-organizations'] });
            queryClient.invalidateQueries({ queryKey: ['admin-organizations'] });
        },
    });
    if (!data?.length) return null;
    return (
        <section aria-labelledby="dissolved" className="space-y-3 rounded-md border bg-card p-4">
            <div>
                <h2 id="dissolved" className="font-semibold">{t('title')}</h2>
                <p className="text-sm text-muted-foreground">{t('hint')}</p>
            </div>
            <ul className="divide-y rounded-md border">
                {data.map(o => (
                    <li key={o.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                        <div className="min-w-0 flex-1 basis-56">
                            <p className="font-medium [overflow-wrap:anywhere]">{o.name}</p>
                            <p className="text-sm text-muted-foreground">{t('by', { user: o.dissolved_by, date: formatDate(o.dissolved_at, 'long') })} · {t(o.erasing ? 'erasing' : 'until', { date: formatDate(o.erase_at, 'long') })}</p>
                        </div>
                        {!o.erasing && (
                            <Button type="button" variant="outline" disabled={restore.isPending} onClick={async () => { if (await confirm(t('confirm', { name: o.name }))) restore.mutate(o); }}>
                                <Undo2 size={16} aria-hidden />{t('restore')}
                            </Button>
                        )}
                    </li>
                ))}
            </ul>
        </section>
    );
}
