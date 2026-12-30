'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Crown, Trash2, UserMinus } from 'lucide-react';
import { toast } from 'sonner';
import api from '@/lib/api';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { organizationError } from '@/lib/organizations';
import type { OrganizationDetail } from '@/types';
import { useRouter } from '@/navigation';
import { DissolveDialog } from './DissolveDialog';

/** Leaves the organization. The last administrator learns why not, and what to do instead. */
export function LeaveButton({ organization }: { organization: OrganizationDetail }) {
    const t = useTranslations('Organization');
    const confirm = useConfirm();
    const router = useRouter();
    const queryClient = useQueryClient();
    const { refresh } = useAuth();
    const [stuck, setStuck] = useState(false);
    const [dissolving, setDissolving] = useState(false);
    const leave = useMutation({
        mutationFn: () => api.post(`/organization/${organization.id}/leave`),
        onSuccess: () => {
            toast.success(t('left', { name: organization.name }));
            queryClient.invalidateQueries({ queryKey: ['organization'] });
            queryClient.invalidateQueries({ queryKey: ['me-badges'] });
            void refresh();
            if (organization.is_private) router.push('/organizations');
        },
        onError: error => {
            if ((error as { response?: { data?: { code?: string } } }).response?.data?.code === 'last_admin') setStuck(true);
            else toast.error(organizationError(error, t, t('leaveFailed')));
        },
    });
    const start = async () => {
        if (organization.viewer_is_admin && organization.admins.length <= 1) return setStuck(true);
        if (await confirm(t(organization.requests_paused ? 'leaveConfirmPaused' : organization.is_open ? 'leaveConfirm' : 'leaveConfirmClosed', { name: organization.name }), { variant: 'danger', confirmText: t('leave') })) leave.mutate();
    };
    return (
        <>
            <button type="button" onClick={start} disabled={leave.isPending}
                className="flex min-h-11 items-center gap-2 rounded-xl bg-muted px-6 py-3 font-medium text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive disabled:opacity-50">
                <UserMinus size={18} aria-hidden />{t('leave')}
            </button>
            <Dialog open={stuck} onOpenChange={setStuck}>
                <DialogContent className="max-w-lg">
                    <DialogHeader className="flex-col items-start justify-start gap-1">
                        <DialogTitle>{t('lastAdmin.title')}</DialogTitle>
                        <DialogDescription>{t('lastAdmin.text')}</DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-2">
                        <Button type="button" onClick={() => { setStuck(false); router.push(`/organization/${organization.id}-${organization.slug}/manage?tab=members`); }}>
                            <Crown size={16} aria-hidden />{t('lastAdmin.handOver')}
                        </Button>
                        <Button type="button" variant="outline" className="text-destructive" onClick={() => { setStuck(false); setDissolving(true); }}>
                            <Trash2 size={16} aria-hidden />{t('dissolve.button')}
                        </Button>
                    </div>
                </DialogContent>
            </Dialog>
            <DissolveDialog id={organization.id} name={organization.name} open={dissolving} onClose={() => setDissolving(false)} />
        </>
    );
}
