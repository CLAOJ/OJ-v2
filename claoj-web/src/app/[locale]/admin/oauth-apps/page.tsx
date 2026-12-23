'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Copy, Edit, KeyRound, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { adminErrorMessage, adminOAuthAppApi, type AdminOAuthApp } from '@/lib/adminApi';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Switch } from '@/components/ui/Switch';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/Table';
import { Textarea } from '@/components/ui/Textarea';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';

type Form = { name: string; website: string; addresses: string; allowEmail: boolean };

const emptyForm: Form = { name: '', website: '', addresses: '', allowEmail: false };
const appsKey = ['admin-oauth-apps'];

/** Apps that offer "Sign in with CLAOJ". The API lets only superusers in. */
export default function OAuthAppsAdminPage() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [form, setForm] = useState<Form | null>(null);
    const [editing, setEditing] = useState<AdminOAuthApp | null>(null);
    const [formError, setFormError] = useState('');
    const [busy, setBusy] = useState(false);
    // The app whose new secret is on screen; closing forgets it.
    const [created, setCreated] = useState<AdminOAuthApp | null>(null);

    const { data: apps, error } = useQuery({
        queryKey: appsKey,
        queryFn: async () => (await adminOAuthAppApi.list()).data.data,
    });

    const openForm = (app: AdminOAuthApp | null) => {
        setEditing(app);
        setFormError('');
        setForm(app
            ? { name: app.name, website: app.website, addresses: app.redirect_uris.join('\n'), allowEmail: app.allow_email }
            : emptyForm);
    };

    /** Runs one change and reloads the list. */
    const run = async (change: () => Promise<void>, onError: (message: string) => void) => {
        if (busy) return;
        setBusy(true);
        try {
            await change();
        } catch (err) {
            onError(adminErrorMessage(err, t('oauthApps.failed')));
        } finally {
            setBusy(false);
            void queryClient.invalidateQueries({ queryKey: appsKey });
        }
    };

    const save = () => run(async () => {
        if (!form) return;
        const input = {
            name: form.name, website: form.website, allow_email: form.allowEmail,
            redirect_uris: form.addresses.split('\n').map((line) => line.trim()).filter(Boolean),
        };
        if (editing) await adminOAuthAppApi.update(editing.id, input);
        else setCreated((await adminOAuthAppApi.create(input)).data);
        setForm(null);
    }, setFormError);

    const toggle = async (app: AdminOAuthApp, enabled: boolean) => {
        if (!enabled && !(await confirm(t('oauthApps.offConfirm', { app: app.name })))) return;
        await run(async () => { await adminOAuthAppApi.update(app.id, { enabled }); }, toast.error);
    };

    const replaceSecret = async (app: AdminOAuthApp) => {
        if (!(await confirm(t('oauthApps.newSecretConfirm', { app: app.name })))) return;
        await run(async () => { setCreated((await adminOAuthAppApi.newSecret(app.id)).data); }, toast.error);
    };

    const remove = async (app: AdminOAuthApp) => {
        if (!(await confirm(t('oauthApps.deleteConfirm', { app: app.name }), { variant: 'danger' }))) return;
        await run(async () => { await adminOAuthAppApi.delete(app.id); }, toast.error);
    };

    const copySecret = async () => {
        try {
            await navigator.clipboard.writeText(created?.secret ?? '');
            toast.success(t('oauthApps.copied'));
        } catch {
            toast.error(t('oauthApps.copyFailed'));
        }
    };

    return (
        <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-3xl font-bold">{t('oauthApps.title')}</h1>
                    <p className="text-muted-foreground mt-1">{t('oauthApps.subtitle')}</p>
                </div>
                <Button onClick={() => openForm(null)}>
                    <Plus className="h-4 w-4" />
                    {t('oauthApps.add')}
                </Button>
            </div>

            {error ? (
                <p role="alert" className="text-sm text-destructive">{adminErrorMessage(error, t('oauthApps.loadFailed'))}</p>
            ) : (
                <div className="border rounded-lg overflow-hidden">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>{t('oauthApps.name')}</TableHead>
                                <TableHead>{t('oauthApps.returnAddresses')}</TableHead>
                                <TableHead>{t('oauthApps.enabled')}</TableHead>
                                <TableHead className="text-right">{t('common.actions')}</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {!apps && (
                                <TableRow>
                                    <TableCell colSpan={4} className="text-center py-8">{t('common.loading')}</TableCell>
                                </TableRow>
                            )}
                            {apps?.map((app) => (
                                <TableRow key={app.id}>
                                    <TableCell>
                                        <div className="font-medium">{app.name}</div>
                                        <div className="font-mono text-xs text-muted-foreground">{app.id}</div>
                                        {app.builtin && <div className="text-xs text-muted-foreground">{t('oauthApps.builtin')}</div>}
                                        {app.allow_email && <div className="text-xs text-muted-foreground">{t('oauthApps.seesEmail')}</div>}
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {app.redirect_uris.map((address) => <div key={address} className="break-all">{address}</div>)}
                                    </TableCell>
                                    <TableCell>
                                        <Switch
                                            checked={app.enabled}
                                            onCheckedChange={(enabled) => toggle(app, enabled)}
                                            disabled={busy}
                                            aria-label={`${t('oauthApps.enabled')}: ${app.name}`}
                                        />
                                    </TableCell>
                                    <TableCell className="text-right">
                                        {!app.builtin && (
                                            <div className="flex justify-end gap-2">
                                                <Button variant="ghost" size="sm" aria-label={t('common.edit')} onClick={() => openForm(app)}>
                                                    <Edit className="h-4 w-4" />
                                                </Button>
                                                <Button variant="ghost" size="sm" aria-label={t('oauthApps.newSecret')} onClick={() => replaceSecret(app)}>
                                                    <KeyRound className="h-4 w-4" />
                                                </Button>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    aria-label={t('common.delete')}
                                                    onClick={() => remove(app)}
                                                    className="text-destructive hover:text-destructive"
                                                >
                                                    <Trash2 className="h-4 w-4" />
                                                </Button>
                                            </div>
                                        )}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </div>
            )}

            <Dialog open={form !== null} onOpenChange={(open) => { if (!open) setForm(null); }}>
                <DialogContent className="max-w-xl">
                    <DialogHeader className="block space-y-1">
                        <DialogTitle>{t(editing ? 'oauthApps.editTitle' : 'oauthApps.createTitle')}</DialogTitle>
                        <DialogDescription>{t('oauthApps.formDesc')}</DialogDescription>
                    </DialogHeader>
                    {form && (
                        <div className="grid gap-4 py-4">
                            <div className="grid gap-2">
                                <Label htmlFor="app-name">{t('oauthApps.name')}</Label>
                                <Input id="app-name" value={form.name} maxLength={100} onChange={(e) => setForm({ ...form, name: e.target.value })} />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="app-website">{t('oauthApps.website')}</Label>
                                <Input id="app-website" type="url" value={form.website} placeholder="https://quiz.example.com" onChange={(e) => setForm({ ...form, website: e.target.value })} />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="app-addresses">{t('oauthApps.returnAddresses')}</Label>
                                <Textarea
                                    id="app-addresses"
                                    value={form.addresses}
                                    placeholder="https://quiz.example.com/auth/callback"
                                    className="font-mono"
                                    aria-describedby="app-addresses-hint"
                                    onChange={(e) => setForm({ ...form, addresses: e.target.value })}
                                />
                                <p id="app-addresses-hint" className="text-xs text-muted-foreground">{t('oauthApps.returnHint')}</p>
                            </div>
                            <div className="flex items-center gap-3">
                                <Switch id="app-email" checked={form.allowEmail} onCheckedChange={(allowEmail) => setForm({ ...form, allowEmail })} />
                                <Label htmlFor="app-email">{t('oauthApps.allowEmail')}</Label>
                            </div>
                            {formError && <p role="alert" className="text-sm text-destructive">{formError}</p>}
                        </div>
                    )}
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setForm(null)}>{t('common.cancel')}</Button>
                        <Button onClick={save} loading={busy} disabled={busy}>{t(editing ? 'common.saveChanges' : 'common.create')}</Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={created !== null} onOpenChange={(open) => { if (!open) setCreated(null); }}>
                <DialogContent className="max-w-xl">
                    <DialogHeader className="block space-y-1">
                        <DialogTitle>{t('oauthApps.secretTitle')}</DialogTitle>
                        <DialogDescription>{t('oauthApps.secretDesc')}</DialogDescription>
                    </DialogHeader>
                    {created && (
                        <dl className="space-y-3 text-sm">
                            <div>
                                <dt className="font-medium">client_id</dt>
                                <dd className="font-mono break-all">{created.id}</dd>
                            </div>
                            <div>
                                <dt className="font-medium">client_secret</dt>
                                <dd className="font-mono break-all">{created.secret}</dd>
                            </div>
                        </dl>
                    )}
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setCreated(null)}>{t('common.close')}</Button>
                        <Button onClick={copySecret}>
                            <Copy className="h-4 w-4" />
                            {t('oauthApps.copySecret')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}
