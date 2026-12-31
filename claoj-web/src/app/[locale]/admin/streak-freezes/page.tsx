'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { adminStreakFreezeApi } from '@/lib/adminApi';
import { EntityPicker, EntityOption } from '@/components/admin/EntityPicker';
import { searchUsers } from '@/lib/adminSearch';
import { apiErrorMessage } from '@/lib/apiError';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from '@/components/ui/Table';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/Dialog';
import { Plus, Snowflake, Trash2 } from 'lucide-react';
import { toast } from 'sonner';

const today = () => new Date().toLocaleDateString('en-CA');

export default function AdminStreakFreezesPage() {
    const t = useTranslations('Admin');
    const canEdit = hasPerm(useAuth().user, 'judge.change_miscconfig');
    const [isCreateOpen, setIsCreateOpen] = useState(false);
    const [deletingId, setDeletingId] = useState<number | null>(null);
    const [day, setDay] = useState(today);
    const [quantity, setQuantity] = useState(1);
    const [reason, setReason] = useState('');
    const [target, setTarget] = useState<'everyone' | 'user'>('everyone');
    const [pickedUser, setPickedUser] = useState<EntityOption | null>(null);
    const [saving, setSaving] = useState(false);

    // EntityPicker passes the picked option, so its label (the username) is
    // known even when the search came from its shared cache.
    const pickUser = (ids: number[], picked?: EntityOption) => {
        setPickedUser(ids.length > 0 ? picked ?? null : null);
    };

    const { data, isLoading, refetch } = useQuery({
        queryKey: ['admin-streak-freezes'],
        queryFn: async () => (await adminStreakFreezeApi.list()).data,
    });
    const grants = data?.data ?? [];

    const openCreate = () => {
        setDay(today());
        setQuantity(1);
        setReason('');
        setTarget('everyone');
        setPickedUser(null);
        setIsCreateOpen(true);
    };

    const handleCreate = async () => {
        if (saving) return;
        setSaving(true);
        try {
            await adminStreakFreezeApi.create({
                day,
                quantity,
                reason: reason.trim(),
                ...(target === 'user' && pickedUser ? { username: pickedUser.label } : {}),
            });
            toast.success(t('streakFreezes.createSuccess'));
            setIsCreateOpen(false);
            refetch();
        } catch (error) {
            toast.error(apiErrorMessage(error, t('streakFreezes.createError')));
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async (id: number) => {
        if (saving) return;
        setSaving(true);
        try {
            await adminStreakFreezeApi.delete(id);
            toast.success(t('streakFreezes.deleteSuccess'));
            setDeletingId(null);
            refetch();
        } catch (error) {
            toast.error(apiErrorMessage(error, t('streakFreezes.deleteError')));
        } finally {
            setSaving(false);
        }
    };

    return (
        <div className="space-y-6">
            <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Snowflake className="text-primary" size={30} />
                        {t('streakFreezes.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">{t('streakFreezes.subtitle')}</p>
                </div>
                {canEdit && (
                    <Button onClick={openCreate}>
                        <Plus className="h-4 w-4 mr-2" />
                        {t('streakFreezes.addButton')}
                    </Button>
                )}
            </div>

            <div className="border rounded-lg overflow-x-auto">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('streakFreezes.colDay')}</TableHead>
                            <TableHead>{t('streakFreezes.colUser')}</TableHead>
                            <TableHead>{t('streakFreezes.colQuantity')}</TableHead>
                            <TableHead>{t('streakFreezes.colReason')}</TableHead>
                            <TableHead>{t('streakFreezes.colCreated')}</TableHead>
                            <TableHead className="text-right">{t('common.actions')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {isLoading ? (
                            <TableRow>
                                <TableCell colSpan={6} className="text-center py-8">{t('common.loading')}</TableCell>
                            </TableRow>
                        ) : grants.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                                    {t('streakFreezes.empty')}
                                </TableCell>
                            </TableRow>
                        ) : grants.map((g) => (
                            <TableRow key={g.id}>
                                <TableCell className="font-mono text-sm">{g.day}</TableCell>
                                <TableCell>
                                    {g.user ? (g.user.username || '#' + g.user.id) : t('streakFreezes.everyone')}
                                </TableCell>
                                <TableCell>❄ {g.quantity}</TableCell>
                                <TableCell>{g.reason}</TableCell>
                                <TableCell className="text-sm text-muted-foreground">
                                    {new Date(g.created_at).toLocaleString()}
                                </TableCell>
                                <TableCell className="text-right">
                                    {canEdit && (
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() => setDeletingId(g.id)}
                                            className="text-destructive hover:text-destructive"
                                            title={t('common.delete')}
                                            aria-label={t('common.delete')}
                                        >
                                            <Trash2 className="h-4 w-4" />
                                        </Button>
                                    )}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </div>

            <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('streakFreezes.createTitle')}</DialogTitle>
                        <DialogDescription>{t('streakFreezes.createDesc')}</DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid gap-2">
                            <Label htmlFor="freeze-day">{t('streakFreezes.dayLabel')}</Label>
                            <Input id="freeze-day" type="date" value={day} onChange={(e) => setDay(e.target.value)} />
                        </div>
                        <fieldset className="space-y-2">
                            <legend className="text-sm font-medium">{t('streakFreezes.targetLabel')}</legend>
                            <div className="flex flex-wrap gap-x-6">
                                <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                                    <input
                                        id="freeze-target-everyone"
                                        type="radio"
                                        name="freeze-target"
                                        className="h-4 w-4 border-input accent-primary"
                                        checked={target === 'everyone'}
                                        onChange={() => setTarget('everyone')}
                                    />
                                    <span>{t('streakFreezes.targetEveryone')}</span>
                                </label>
                                <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                                    <input
                                        id="freeze-target-user"
                                        type="radio"
                                        name="freeze-target"
                                        className="h-4 w-4 border-input accent-primary"
                                        checked={target === 'user'}
                                        onChange={() => setTarget('user')}
                                    />
                                    <span>{t('streakFreezes.targetUser')}</span>
                                </label>
                            </div>
                            {target === 'user' && (
                                <EntityPicker
                                    id="freeze-user"
                                    label={t('streakFreezes.userLabel')}
                                    value={pickedUser ? [pickedUser.id] : []}
                                    onChange={pickUser}
                                    search={searchUsers}
                                    queryKey="users"
                                    single
                                />
                            )}
                        </fieldset>
                        <div className="grid gap-2">
                            <Label htmlFor="freeze-quantity">{t('streakFreezes.quantityLabel')}</Label>
                            <Input
                                id="freeze-quantity"
                                type="number"
                                min={1}
                                max={10}
                                value={quantity}
                                onChange={(e) => setQuantity(Number(e.target.value))}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="freeze-reason">{t('streakFreezes.reasonLabel')}</Label>
                            <Input
                                id="freeze-reason"
                                value={reason}
                                maxLength={255}
                                onChange={(e) => setReason(e.target.value)}
                                placeholder={t('streakFreezes.reasonPlaceholder')}
                            />
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setIsCreateOpen(false)}>
                            {t('common.cancel')}
                        </Button>
                        <Button
                            onClick={handleCreate}
                            loading={saving}
                            disabled={saving || !day || !reason.trim() || (target === 'user' && !pickedUser)}
                        >
                            {t('common.create')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={deletingId !== null} onOpenChange={() => setDeletingId(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('streakFreezes.deleteTitle')}</DialogTitle>
                        <DialogDescription>{t('streakFreezes.deleteDesc')}</DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setDeletingId(null)}>
                            {t('common.cancel')}
                        </Button>
                        <Button
                            variant="destructive"
                            onClick={() => deletingId && handleDelete(deletingId)}
                            loading={saving}
                            disabled={saving}
                        >
                            {t('common.delete')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}
