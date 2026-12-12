'use client';

import { useEffect, useState } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { adminAchievementApi, adminErrorMessage } from '@/lib/adminApi';
import type { AdminAchievement, AdminAchievementCreateRequest } from '@/types';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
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
import { ACHIEVEMENT_ICON_NAMES, achievementIcon } from '@/components/achievements/icons';
import { toast } from 'sonner';
import { Plus, Pencil, Gift } from 'lucide-react';

const COLOURS = ['#737373', '#008000', '#037d75', '#0000ff', '#aa00aa', '#b85600', '#d10000'];
const TEMPLATES = ['problem_group_complete', 'contest_top_n', 'type_count', 'org_member_solves'] as const;

interface FormState {
    nameVi: string;
    nameEn: string;
    descVi: string;
    descEn: string;
    icon: string;
    colour: string;
    kind: 'manual' | 'template';
    template: string;
    hidden: boolean;
    active: boolean;
    groupId: string;
    contestId: string;
    typeId: string;
    orgId: string;
    count: string;
}

const EMPTY_FORM: FormState = {
    nameVi: '', nameEn: '', descVi: '', descEn: '',
    icon: 'Award', colour: '#037d75', kind: 'manual', template: 'problem_group_complete',
    hidden: false, active: true,
    groupId: '', contestId: '', typeId: '', orgId: '', count: '3',
};

function formParams(form: FormState): Record<string, number> {
    switch (form.template) {
        case 'problem_group_complete':
            return { group_id: Number(form.groupId) };
        case 'contest_top_n':
            return { contest_id: Number(form.contestId), n: Number(form.count) };
        case 'type_count':
            return { type_id: Number(form.typeId), n: Number(form.count) };
        case 'org_member_solves':
            return { org_id: Number(form.orgId), n: Number(form.count) };
    }
    return {};
}

export default function AchievementsAdminPage() {
    const t = useTranslations('Admin');
    const en = useLocale() === 'en';
    const [rows, setRows] = useState<AdminAchievement[]>([]);
    const [loading, setLoading] = useState(false);
    const [formOpen, setFormOpen] = useState(false);
    const [editing, setEditing] = useState<AdminAchievement | null>(null);
    const [form, setForm] = useState<FormState>(EMPTY_FORM);
    const [saving, setSaving] = useState(false);
    const [awarding, setAwarding] = useState<AdminAchievement | null>(null);
    const [username, setUsername] = useState('');

    const load = async () => {
        setLoading(true);
        try {
            const res = await adminAchievementApi.list();
            setRows(res.data.data);
        } catch (error) {
            toast.error(adminErrorMessage(error, t('achievements.loadFailed')));
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        load();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const openCreate = () => {
        setEditing(null);
        setForm(EMPTY_FORM);
        setFormOpen(true);
    };

    const openEdit = (row: AdminAchievement) => {
        setEditing(row);
        const params = row.params ?? {};
        setForm({
            nameVi: row.name_vi,
            nameEn: row.name_en,
            descVi: row.desc_vi,
            descEn: row.desc_en,
            icon: row.icon || 'Award',
            colour: row.colour || '#037d75',
            kind: row.kind === 'template' ? 'template' : 'manual',
            template: row.template || 'problem_group_complete',
            hidden: row.hidden,
            active: row.active,
            groupId: params.group_id ? String(params.group_id) : '',
            contestId: params.contest_id ? String(params.contest_id) : '',
            typeId: params.type_id ? String(params.type_id) : '',
            orgId: params.org_id ? String(params.org_id) : '',
            count: params.n ? String(params.n) : '3',
        });
        setFormOpen(true);
    };

    const submit = async () => {
        setSaving(true);
        try {
            const payload: AdminAchievementCreateRequest = {
                name_vi: form.nameVi,
                name_en: form.nameEn,
                desc_vi: form.descVi,
                desc_en: form.descEn,
                icon: form.icon,
                colour: form.colour,
                hidden: form.hidden,
                active: form.active,
                kind: form.kind,
                ...(form.kind === 'template' ? { template: form.template, params: formParams(form) } : {}),
            };
            if (editing) {
                await adminAchievementApi.update(editing.id, payload);
            } else {
                await adminAchievementApi.create(payload);
            }
            setFormOpen(false);
            await load();
        } catch (error) {
            toast.error(adminErrorMessage(error, t('achievements.saveFailed')));
        } finally {
            setSaving(false);
        }
    };

    const toggleFlag = async (row: AdminAchievement, field: 'hidden' | 'active') => {
        try {
            await adminAchievementApi.update(row.id, { [field]: !row[field] });
            await load();
        } catch (error) {
            toast.error(adminErrorMessage(error, t('achievements.saveFailed')));
        }
    };

    const submitAward = async (mode: 'award' | 'revoke') => {
        if (!awarding || !username.trim()) return;
        try {
            if (mode === 'award') {
                await adminAchievementApi.award(awarding.id, username.trim());
            } else {
                await adminAchievementApi.revoke(awarding.id, username.trim());
            }
            setAwarding(null);
            setUsername('');
            await load();
        } catch (error) {
            toast.error(adminErrorMessage(error, t('achievements.awardFailed')));
        }
    };

    const set = (patch: Partial<FormState>) => setForm((current) => ({ ...current, ...patch }));

    const paramField = () => {
        if (form.kind !== 'template') return null;
        switch (form.template) {
            case 'problem_group_complete':
                return (
                    <div className="space-y-1">
                        <Label htmlFor="ach-group">{t('achievements.groupId')}</Label>
                        <Input id="ach-group" type="number" value={form.groupId} onChange={(e) => set({ groupId: e.target.value })} />
                    </div>
                );
            case 'contest_top_n':
                return (
                    <>
                        <div className="space-y-1">
                            <Label htmlFor="ach-contest">{t('achievements.contestId')}</Label>
                            <Input id="ach-contest" type="number" value={form.contestId} onChange={(e) => set({ contestId: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-contest-n">{t('achievements.count')}</Label>
                            <Input id="ach-contest-n" type="number" value={form.count} onChange={(e) => set({ count: e.target.value })} />
                        </div>
                    </>
                );
            case 'type_count':
                return (
                    <>
                        <div className="space-y-1">
                            <Label htmlFor="ach-type">{t('achievements.typeId')}</Label>
                            <Input id="ach-type" type="number" value={form.typeId} onChange={(e) => set({ typeId: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-type-n">{t('achievements.count')}</Label>
                            <Input id="ach-type-n" type="number" value={form.count} onChange={(e) => set({ count: e.target.value })} />
                        </div>
                    </>
                );
            case 'org_member_solves':
                return (
                    <>
                        <div className="space-y-1">
                            <Label htmlFor="ach-org">{t('achievements.orgId')}</Label>
                            <Input id="ach-org" type="number" value={form.orgId} onChange={(e) => set({ orgId: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-org-n">{t('achievements.count')}</Label>
                            <Input id="ach-org-n" type="number" value={form.count} onChange={(e) => set({ count: e.target.value })} />
                        </div>
                    </>
                );
        }
        return null;
    };

    return (
        <div className="space-y-4">
            <div className="flex items-center justify-between gap-2">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">{t('achievements.title')}</h1>
                    <p className="text-sm text-muted-foreground">{t('achievements.subtitle')}</p>
                </div>
                <Button onClick={openCreate}>
                    <Plus size={16} /> {t('achievements.create')}
                </Button>
            </div>

            <div className="bg-card border rounded-md overflow-x-auto">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('achievements.colName')}</TableHead>
                            <TableHead>{t('achievements.colKey')}</TableHead>
                            <TableHead>{t('achievements.colKind')}</TableHead>
                            <TableHead>{t('achievements.colHidden')}</TableHead>
                            <TableHead>{t('achievements.colActive')}</TableHead>
                            <TableHead>{t('achievements.colActions')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell colSpan={6} className="text-center text-muted-foreground py-8">…</TableCell>
                            </TableRow>
                        ) : rows.map((row) => {
                            const Icon = achievementIcon(row.icon);
                            return (
                                <TableRow key={row.id}>
                                    <TableCell>
                                        <div className="flex items-center gap-2">
                                            <Icon size={16} style={{ color: row.colour }} />
                                            <div className="min-w-0">
                                                <p className="text-sm font-medium truncate">{en ? row.name_en : row.name_vi}</p>
                                                <p className="text-xs text-muted-foreground truncate">{en ? row.name_vi : row.name_en}</p>
                                            </div>
                                        </div>
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">{row.key}</TableCell>
                                    <TableCell className="text-xs">{row.kind}{row.template ? ` · ${row.template}` : ''}</TableCell>
                                    <TableCell>
                                        <button
                                            type="button"
                                            onClick={() => toggleFlag(row, 'hidden')}
                                            className="text-sm px-2 py-1 rounded border hover:bg-muted max-sm:inline-flex max-sm:min-h-10 max-sm:min-w-10 max-sm:items-center max-sm:justify-center"
                                            aria-pressed={row.hidden}
                                            aria-label={t('achievements.hiddenFlag')}
                                        >
                                            {row.hidden ? '✓' : '-'}
                                        </button>
                                    </TableCell>
                                    <TableCell>
                                        <button
                                            type="button"
                                            onClick={() => toggleFlag(row, 'active')}
                                            className="text-sm px-2 py-1 rounded border hover:bg-muted max-sm:inline-flex max-sm:min-h-10 max-sm:min-w-10 max-sm:items-center max-sm:justify-center"
                                            aria-pressed={row.active}
                                            aria-label={t('achievements.activeFlag')}
                                        >
                                            {row.active ? '✓' : '-'}
                                        </button>
                                    </TableCell>
                                    <TableCell>
                                        <div className="flex items-center gap-1">
                                            {!row.builtin && (
                                                <Button variant="ghost" size="sm" onClick={() => openEdit(row)} title={t('achievements.edit')}>
                                                    <Pencil size={14} />
                                                </Button>
                                            )}
                                            {row.kind === 'manual' && (
                                                <Button variant="ghost" size="sm" onClick={() => { setAwarding(row); setUsername(''); }} title={t('achievements.award')}>
                                                    <Gift size={14} />
                                                </Button>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            );
                        })}
                    </TableBody>
                </Table>
            </div>

            <Dialog open={formOpen} onOpenChange={setFormOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{editing ? t('achievements.edit') : t('achievements.create')}</DialogTitle>
                        <DialogDescription>{t('achievements.subtitle')}</DialogDescription>
                    </DialogHeader>
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                        <div className="space-y-1">
                            <Label htmlFor="ach-name-vi">{t('achievements.nameVi')}</Label>
                            <Input id="ach-name-vi" value={form.nameVi} onChange={(e) => set({ nameVi: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-name-en">{t('achievements.nameEn')}</Label>
                            <Input id="ach-name-en" value={form.nameEn} onChange={(e) => set({ nameEn: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-desc-vi">{t('achievements.descVi')}</Label>
                            <Input id="ach-desc-vi" value={form.descVi} onChange={(e) => set({ descVi: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-desc-en">{t('achievements.descEn')}</Label>
                            <Input id="ach-desc-en" value={form.descEn} onChange={(e) => set({ descEn: e.target.value })} />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-icon">{t('achievements.icon')}</Label>
                            <Select id="ach-icon" value={form.icon} onChange={(e) => set({ icon: e.target.value })}>
                                {ACHIEVEMENT_ICON_NAMES.map((name) => <option key={name} value={name}>{name}</option>)}
                            </Select>
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-colour">{t('achievements.colour')}</Label>
                            <Select id="ach-colour" value={form.colour} onChange={(e) => set({ colour: e.target.value })}>
                                {COLOURS.map((colour) => <option key={colour} value={colour}>{colour}</option>)}
                            </Select>
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ach-kind">{t('achievements.kind')}</Label>
                            <Select id="ach-kind" value={form.kind} onChange={(e) => set({ kind: e.target.value as FormState['kind'] })}>
                                <option value="manual">{t('achievements.kindManual')}</option>
                                <option value="template">{t('achievements.kindTemplate')}</option>
                            </Select>
                        </div>
                        {form.kind === 'template' && (
                            <div className="space-y-1">
                                <Label htmlFor="ach-template">{t('achievements.template')}</Label>
                                <Select id="ach-template" value={form.template} onChange={(e) => set({ template: e.target.value })}>
                                    {TEMPLATES.map((name) => (
                                        <option key={name} value={name}>
                                            {t(`achievements.${{
                                                problem_group_complete: 'templateGroup',
                                                contest_top_n: 'templateContestTop',
                                                type_count: 'templateTypeCount',
                                                org_member_solves: 'templateOrgSolves',
                                            }[name]}`)}
                                        </option>
                                    ))}
                                </Select>
                            </div>
                        )}
                        {paramField()}
                        <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                            <input type="checkbox" checked={form.hidden} onChange={(e) => set({ hidden: e.target.checked })} />
                            {t('achievements.hiddenFlag')}
                        </label>
                        <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                            <input type="checkbox" checked={form.active} onChange={(e) => set({ active: e.target.checked })} />
                            {t('achievements.activeFlag')}
                        </label>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setFormOpen(false)} disabled={saving}>{t('common.cancel')}</Button>
                        <Button onClick={submit} disabled={saving}>{t('common.save')}</Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={!!awarding} onOpenChange={(open) => !open && setAwarding(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('achievements.awardTitle')}</DialogTitle>
                        <DialogDescription>{en ? awarding?.name_en : awarding?.name_vi}</DialogDescription>
                    </DialogHeader>
                    <div className="space-y-1">
                        <Label htmlFor="ach-username">{t('achievements.username')}</Label>
                        <Input id="ach-username" value={username} onChange={(e) => setUsername(e.target.value)} />
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setAwarding(null)}>{t('common.cancel')}</Button>
                        <Button variant="destructive" onClick={() => submitAward('revoke')} disabled={!username.trim()}>
                            {t('achievements.revoke')}
                        </Button>
                        <Button onClick={() => submitAward('award')} disabled={!username.trim()}>
                            {t('achievements.award')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}