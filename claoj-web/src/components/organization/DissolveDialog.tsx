'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { Input } from '@/components/ui/Input';
import { organizationApi, organizationError } from '@/lib/organizations';
import { Link, useRouter } from '@/navigation';

/** Says what is lost, and dissolves once the name is typed. Only for the last administrator. */
export function DissolveDialog({ id, name, open, onClose }: { id: number; name: string; open: boolean; onClose: () => void }) {
    const t = useTranslations('Organization');
    const tCommon = useTranslations('Common');
    const router = useRouter();
    const queryClient = useQueryClient();
    const { refresh } = useAuth();
    const [typed, setTyped] = useState('');
    const { data: loss, isError } = useQuery({
        queryKey: ['organization-loss', id],
        queryFn: () => organizationApi.loss(id),
        enabled: open,
        staleTime: 0,
    });
    const dissolve = useMutation({
        mutationFn: () => organizationApi.dissolve(id, typed.trim()),
        onSuccess: () => {
            toast.success(t('dissolve.done', { name }));
            queryClient.removeQueries({ queryKey: ['organization', String(id)] });
            queryClient.invalidateQueries({ queryKey: ['me-badges'] });
            void refresh();
            router.push('/organizations');
        },
    });
    const close = () => { setTyped(''); dissolve.reset(); onClose(); };
    return (
        <Dialog open={open} onOpenChange={next => !next && close()}>
            <DialogContent className="max-w-lg">
                <DialogHeader className="flex-col items-start justify-start gap-1">
                    <DialogTitle>{t('dissolve.title', { name })}</DialogTitle>
                    <DialogDescription>{t('dissolve.warning')}</DialogDescription>
                </DialogHeader>
                {isError ? <p role="alert" className="text-sm text-destructive">{t('dissolve.loadFailed')}</p>
                    : !loss ? <p role="status" className="text-sm text-muted-foreground">{tCommon('loading')}</p>
                        : !loss.last_admin ? (
                            <p className="text-sm">
                                {t('dissolve.notLast')}{' '}
                                <Link href={`/organization/${id}/manage?tab=members`} onClick={close} className="font-medium text-primary underline underline-offset-4">{t('members')}</Link>
                            </p>
                        ) : (
                            <form className="space-y-4" onSubmit={e => { e.preventDefault(); if (typed.trim() === name) dissolve.mutate(); }}>
                                <ul className="list-disc space-y-1 pl-5 text-sm">
                                    <li>{t('dissolve.problems', { count: loss.problems })}</li>
                                    <li>{t('dissolve.contests', { count: loss.contests })}</li>
                                    <li>{t('dissolve.members', { count: loss.members })}</li>
                                    {loss.running > 0 && <li className="font-medium text-destructive">{t('dissolve.running', { count: loss.running })}</li>}
                                </ul>
                                <div className="space-y-2">
                                    <label htmlFor="dissolve-name" className="block text-sm font-medium">{t('dissolve.type', { name })}</label>
                                    <Input id="dissolve-name" autoComplete="off" value={typed} onChange={e => setTyped(e.target.value)} />
                                </div>
                                {dissolve.isError && <p role="alert" className="text-sm text-destructive">{organizationError(dissolve.error, t, t('dissolve.failed'))}</p>}
                                <DialogFooter>
                                    <Button type="button" variant="outline" onClick={close}>{tCommon('cancel')}</Button>
                                    <Button type="submit" variant="destructive" loading={dissolve.isPending} disabled={typed.trim() !== name}>{t('dissolve.button')}</Button>
                                </DialogFooter>
                            </form>
                        )}
            </DialogContent>
        </Dialog>
    );
}
