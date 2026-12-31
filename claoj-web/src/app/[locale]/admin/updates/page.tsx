'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { ExternalLink, Pencil, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Skeleton } from '@/components/ui/Skeleton';
import { apiErrorMessage } from '@/lib/apiError';
import { formatShortDate } from '@/lib/date';
import { updatesApi, type SiteUpdate } from '@/lib/updates';
import { Link } from '@/navigation';

const PER_PAGE = 20;
const EMPTY = { title_vi: '', title_en: '', text_vi: '', text_en: '' };
const LANGUAGES = ['vi', 'en'] as const;

function Editor({ entry, onClose }: { entry: SiteUpdate | null; onClose: () => void }) {
    const t = useTranslations('Admin.updates');
    const tc = useTranslations('Admin.common');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [form, setForm] = useState(entry ? { title_vi: entry.title_vi, title_en: entry.title_en, text_vi: entry.text_vi, text_en: entry.text_en } : EMPTY);
    const published = !!entry?.published_at;
    const complete = Object.values(form).every(v => v.trim());
    const save = useMutation({
        mutationFn: (publish: boolean) => updatesApi.save(entry?.id ?? null, { ...form, published: publish }),
        onSuccess: (_, publish) => {
            toast.success(t(publish && !published ? 'publishedToast' : 'savedToast'));
            for (const key of [['admin-updates'], ['updates']]) queryClient.invalidateQueries({ queryKey: key });
            onClose();
        },
        onError: error => toast.error(apiErrorMessage(error, t('saveFailed'))),
    });
    const publish = async () => {
        if (await confirm(t('publishConfirm'), { title: t('publish'), confirmText: t('publish'), variant: 'info' })) save.mutate(true);
    };
    return (
        <section aria-label={t(entry ? 'edit' : 'add')} className="space-y-6 rounded-md border bg-card p-4 md:p-6">
            <h2 className="text-xl font-semibold">{t(entry ? 'edit' : 'add')}</h2>
            <div className="grid gap-6 xl:grid-cols-2">
                {LANGUAGES.map(lang => (
                    <div key={lang} className="min-w-0 space-y-4" lang={lang}>
                        <div className="space-y-2">
                            <Label htmlFor={`title-${lang}`}>{t(`title_${lang}`)}</Label>
                            <Input id={`title-${lang}`} maxLength={150} value={form[`title_${lang}`]} onChange={e => setForm({ ...form, [`title_${lang}`]: e.target.value })} />
                        </div>
                        <div className="space-y-2">
                            <Label htmlFor={`text-${lang}`}>{t(`text_${lang}`)}</Label>
                            <MarkdownEditor value={form[`text_${lang}`]} onChange={text => setForm(old => ({ ...old, [`text_${lang}`]: text }))} rows={8} textareaProps={{ id: `text-${lang}` }} />
                        </div>
                    </div>
                ))}
            </div>
            {!complete && <p id="incomplete" className="text-sm text-muted-foreground">{t('incomplete')}</p>}
            <div className="flex flex-wrap gap-2">
                {!published && <Button type="button" className="min-h-10" disabled={!complete || save.isPending} aria-describedby={complete ? undefined : 'incomplete'} onClick={publish}>{t('publish')}</Button>}
                <Button type="button" variant={published ? 'default' : 'outline'} className="min-h-10"
                    disabled={save.isPending || (published ? !complete : !form.title_vi.trim() && !form.title_en.trim())} onClick={() => save.mutate(published)}>
                    {published ? tc('save') : t('saveDraft')}
                </Button>
                <Button type="button" variant="ghost" className="min-h-10" onClick={onClose}>{tc('cancel')}</Button>
            </div>
        </section>
    );
}

export default function AdminUpdatesPage() {
    const t = useTranslations('Admin.updates');
    const tc = useTranslations('Admin.common');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [page, setPage] = useState(1);
    // undefined: closed; null: a new entry
    const [editing, setEditing] = useState<SiteUpdate | null | undefined>(undefined);
    const { data, isLoading, error, refetch } = useQuery({ queryKey: ['admin-updates', page], queryFn: () => updatesApi.all(page, PER_PAGE) });
    const remove = useMutation({
        mutationFn: (id: number) => updatesApi.remove(id),
        onSuccess: () => {
            toast.success(t('deletedToast'));
            for (const key of [['admin-updates'], ['updates']]) queryClient.invalidateQueries({ queryKey: key });
        },
        onError: e => toast.error(apiErrorMessage(e, t('deleteFailed'))),
    });
    const nameOf = (u: SiteUpdate) => u.title_vi || u.title_en;
    return (
        <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <h1 className="text-3xl font-bold">{t('title')}</h1>
                    <p className="mt-1 text-muted-foreground">{t('subtitle')}</p>
                </div>
                {editing === undefined && <Button type="button" className="min-h-10" onClick={() => setEditing(null)}><Plus size={16} aria-hidden />{t('add')}</Button>}
            </div>
            {editing !== undefined && <Editor key={editing?.id ?? 'new'} entry={editing} onClose={() => setEditing(undefined)} />}
            {isLoading ? <Skeleton className="h-40 w-full rounded-md" />
                : error ? <ErrorState message={apiErrorMessage(error, t('loadFailed'))} onRetry={() => refetch()} />
                    : !data?.data.length ? <p className="rounded-md border border-dashed p-8 text-center text-muted-foreground">{t('empty')}</p>
                        : (
                            <ul className="divide-y rounded-md border bg-card">
                                {data.data.map(u => (
                                    <li key={u.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
                                        <div className="min-w-0 flex-1 basis-56 space-y-1">
                                            <p className="font-medium [overflow-wrap:anywhere]">{nameOf(u)}</p>
                                            <p className="text-sm text-muted-foreground">
                                                {u.published_at ? formatShortDate(u.published_at) : <Badge variant="secondary">{t('draft')}</Badge>}
                                            </p>
                                        </div>
                                        <div className="flex gap-1">
                                            {u.published_at && (
                                                <Link href={`/updates/${u.id}`} aria-label={t('open', { title: nameOf(u) })} title={t('open', { title: nameOf(u) })} className="inline-flex h-10 w-10 items-center justify-center rounded-md hover:bg-accent/10"><ExternalLink size={18} aria-hidden /></Link>
                                            )}
                                            <Button type="button" variant="ghost" className="h-10 w-10 p-0" title={tc('edit')} aria-label={`${tc('edit')}: ${nameOf(u)}`}
                                                onClick={() => { setEditing(u); window.scrollTo(0, 0); }}><Pencil size={18} aria-hidden /></Button>
                                            <Button type="button" variant="ghost" className="h-10 w-10 p-0 text-destructive" title={tc('delete')} aria-label={`${tc('delete')}: ${nameOf(u)}`} disabled={remove.isPending}
                                                onClick={async () => { if (await confirm(t('deleteConfirm', { title: nameOf(u) }), { variant: 'danger', confirmText: tc('delete') })) { if (editing?.id === u.id) setEditing(undefined); remove.mutate(u.id); } }}><Trash2 size={18} aria-hidden /></Button>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        )}
            {(data?.total ?? 0) > PER_PAGE && <PaginationBar page={page} onPageChange={setPage} total={data?.total} pageSize={PER_PAGE} />}
        </div>
    );
}
