'use client';

import React, { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation } from '@tanstack/react-query';
import { Info } from 'lucide-react';
import { toast } from 'sonner';
import api, { type ApiError } from '@/lib/api';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/Dialog';
import { useAuth } from '@/components/providers/AuthProvider';
import { Link, useRouter } from '@/navigation';

// The reasons claoj/api/v2/auth/account_delete.go codes for this endpoint.
const WRONG_PASSWORD = 'current password is incorrect';
const ADMIN_BLOCKED = 'admin accounts cannot be deleted';

/** v1 settings danger zone: self-service account closure (POST /auth/account/delete). */
export function DangerZone() {
    const t = useTranslations('Settings');
    const tc = useTranslations('Common');
    const router = useRouter();
    const { user, clearSession } = useAuth();

    const [open, setOpen] = useState(false);
    const [confirmUsername, setConfirmUsername] = useState('');
    const [password, setPassword] = useState('');
    const [error, setError] = useState<string | null>(null);
    /** Organizations that would be left without an administrator. */
    const [stuck, setStuck] = useState<{ id: number; name: string }[]>([]);

    const username = user?.username ?? '';
    // Typing the username is what turns a stray click into a decision; the
    // server checks it again, this only gates the button.
    const canSubmit = username !== '' && confirmUsername === username;

    const close = () => {
        setOpen(false);
        setConfirmUsername('');
        setPassword('');
        setError(null);
        setStuck([]);
    };

    const { mutate: deleteAccount, isPending } = useMutation({
        mutationFn: async () => {
            await api.post('/auth/account/delete', { password, confirm: confirmUsername });
        },
        onSuccess: () => {
            close();
            // The endpoint already revoked the refresh token and cleared the
            // cookies. clearSession drops the client copy of the session without
            // the /login redirect `logout()` performs, so the toast and the
            // trip home below actually reach the user.
            clearSession();
            toast.success(t('deleteAccountSuccess'));
            router.push('/');
        },
        onError: (err: unknown) => {
            // The server codes its own reasons in the `error` field; anything
            // else on that status (an expired session, an unknown failure) gets
            // the generic line. The `message` field is English prose written for
            // the API, so it stays out of the UI: every answer is i18n.
            const error = (err as ApiError)?.response?.data?.error;
            const status = (err as ApiError)?.response?.status;
            if (status === 401 && error === WRONG_PASSWORD) {
                setError(t('deleteAccountWrongPassword'));
            } else if (status === 403 && error === ADMIN_BLOCKED) {
                setError(t('deleteAccountAdminBlocked'));
            } else if (status === 409) {
                const { organizations } = (err as { response: { data: { organizations?: { id: number; name: string }[] } } }).response.data;
                setStuck(organizations ?? []);
                setError(t('deleteAccountLastAdmin'));
            } else {
                setError(t('deleteAccountError'));
            }
        },
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!canSubmit || isPending) return;
        setError(null);
        deleteAccount();
    };

    return (
        <section className="space-y-4">
            <div className="flex items-center gap-2 text-destructive font-bold">
                <Info size={18} />
                {t('dangerZone')}
            </div>
            <p className="text-sm text-muted-foreground">
                {t('deleteAccountWarning')}
            </p>
            <button
                type="button"
                onClick={() => setOpen(true)}
                className="px-6 h-12 rounded-xl bg-destructive text-destructive-foreground font-bold hover:bg-destructive/90 transition-all flex items-center gap-2"
            >
                {t('deleteAccount')}
            </button>

            <Dialog open={open} onOpenChange={(next) => (next ? setOpen(true) : close())}>
                <DialogContent>
                    <form onSubmit={submit} className="space-y-4">
                        <DialogHeader>
                            <DialogTitle>{t('deleteAccount')}</DialogTitle>
                            <DialogDescription>{t('deleteAccountWarning')}</DialogDescription>
                        </DialogHeader>

                        <div className="space-y-2">
                            <Label htmlFor="delete-account-confirm">
                                {t('deleteAccountConfirmLabel', { username })}
                            </Label>
                            <Input
                                id="delete-account-confirm"
                                autoComplete="off"
                                value={confirmUsername}
                                onChange={(e) => {
                                    setConfirmUsername(e.target.value);
                                    setError(null);
                                }}
                                placeholder={username}
                            />
                        </div>

                        <div className="space-y-2">
                            <Label htmlFor="delete-account-password">{t('passwordLabel')}</Label>
                            <Input
                                id="delete-account-password"
                                type="password"
                                autoComplete="current-password"
                                value={password}
                                onChange={(e) => {
                                    setPassword(e.target.value);
                                    setError(null);
                                }}
                                placeholder={t('confirmPasswordPlaceholder')}
                            />
                        </div>

                        {error && (
                            <p role="alert" className="text-sm text-destructive">
                                {error}
                            </p>
                        )}
                        {error && stuck.length > 0 && (
                            <ul className="list-disc pl-5 text-sm">
                                {stuck.map(o => <li key={o.id}><Link href={`/organization/${o.id}/manage?tab=members`} className="text-primary underline underline-offset-4">{o.name}</Link></li>)}
                            </ul>
                        )}

                        <DialogFooter>
                            <Button type="button" variant="outline" onClick={close}>
                                {tc('cancel')}
                            </Button>
                            <Button type="submit" variant="destructive" disabled={!canSubmit} loading={isPending}>
                                {tc('confirm')}
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
        </section>
    );
}
