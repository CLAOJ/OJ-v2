'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { ArrowDown, ArrowLeft, ArrowUp, Pencil, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { adminExamApi, type ExamCategory } from '@/lib/exams';
import { slugify } from '@/lib/lessons';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

const status = (err: unknown) => (err as { response?: { status?: number } }).response?.status;

export default function ExamCategoriesPage() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const canPublish = hasPerm(useAuth().user, 'judge.publish_exam');
    /** The category in the form; 0 is a new one. */
    const [editing, setEditing] = useState<number | null>(null);
    const [busy, setBusy] = useState(false);
    const { data, error, refetch } = useQuery({
        queryKey: ['admin-exams'],
        queryFn: async () => (await adminExamApi.list()).data,
        staleTime: 0,
    });
    const categories = data?.categories ?? [];
    const uses = (id: number) => data?.data.filter(e => e.category_id === id).length ?? 0;

    const change = async (action: () => Promise<unknown>, failed: (err: unknown) => string) => {
        if (busy) return;
        setBusy(true);
        try {
            await action();
        } catch (err) {
            toast.error(failed(err));
        }
        await refetch();
        setBusy(false);
    };
    const move = (i: number, by: number) => {
        const ids = categories.map(c => c.id);
        const j = i + by;
        if (j < 0 || j >= ids.length) return;
        [ids[i], ids[j]] = [ids[j], ids[i]];
        change(() => adminExamApi.orderCategories(ids), err => t(status(err) === 409 ? 'exams.orderChanged' : 'lessons.actionError'));
    };
    const remove = async (c: ExamCategory) => {
        if (uses(c.id) > 0) {
            toast.error(t('exams.categoryInUse', { count: uses(c.id) }));
            return;
        }
        if (!await confirm(t('exams.deleteCategoryConfirm', { title: c.name }), { variant: 'danger', confirmText: t('common.delete') })) return;
        change(() => adminExamApi.removeCategory(c.id), err => t(status(err) === 409 ? 'exams.categoryJustUsed' : 'lessons.actionError'));
    };
    const saved = () => { setEditing(null); refetch(); };

    return (
        <div className="space-y-6">
            <Link href="/admin/exams" className="inline-flex items-center gap-2 py-2 text-sm text-muted-foreground hover:text-foreground">
                <ArrowLeft className="h-4 w-4" />
                {t('exams.backToList')}
            </Link>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="text-3xl font-bold">{t('exams.categories')}</h1>
                {canPublish && editing !== 0 && <Button onClick={() => setEditing(0)}><Plus className="h-4 w-4" />{t('exams.newCategory')}</Button>}
            </div>

            {error && <ErrorState message={t('exams.loadError')} onRetry={() => refetch()} />}
            {editing === 0 && <CategoryForm category={null} onDone={saved} onCancel={() => setEditing(null)} />}
            {!data ? (
                !error && <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : categories.length === 0 ? (
                <p className="text-muted-foreground">{t('exams.noCategories')}</p>
            ) : (
                <ol className="divide-y rounded-md border bg-card">
                    {categories.map((c, i) => (editing === c.id ? (
                        <li key={c.id} className="p-2"><CategoryForm category={c} onDone={saved} onCancel={() => setEditing(null)} /></li>
                    ) : (
                        <li key={c.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-2">
                            <span className="min-w-40 flex-1">
                                <span className="block font-medium">{c.name}</span>
                                <span className="text-sm text-muted-foreground">{t('exams.examCount', { count: uses(c.id) })}</span>
                            </span>
                            {canPublish && (
                                <span className="flex">
                                    <Button variant="ghost" size="icon" className="aria-disabled:opacity-40" aria-disabled={i === 0 || busy}
                                        aria-label={t('lessons.moveUp', { title: c.name })} onClick={() => move(i, -1)}><ArrowUp className="h-4 w-4" /></Button>
                                    <Button variant="ghost" size="icon" className="aria-disabled:opacity-40" aria-disabled={i === categories.length - 1 || busy}
                                        aria-label={t('lessons.moveDown', { title: c.name })} onClick={() => move(i, 1)}><ArrowDown className="h-4 w-4" /></Button>
                                    <Button variant="ghost" size="icon" aria-label={t('lessons.editNamed', { title: c.name })}
                                        onClick={() => setEditing(c.id)}><Pencil className="h-4 w-4" /></Button>
                                    <Button variant="ghost" size="icon" className="text-destructive" aria-label={t('lessons.deleteNamed', { title: c.name })}
                                        onClick={() => remove(c)}><Trash2 className="h-4 w-4" /></Button>
                                </span>
                            )}
                        </li>
                    )))}
                </ol>
            )}
        </div>
    );
}

function CategoryForm({ category, onDone, onCancel }: { category: ExamCategory | null; onDone: () => void; onCancel: () => void }) {
    const t = useTranslations('Admin');
    const [name, setName] = useState(category?.name ?? '');
    const [slug, setSlug] = useState(category?.slug ?? '');
    const [slugFollows, setSlugFollows] = useState(!category);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState('');

    const save = async (e: React.FormEvent) => {
        e.preventDefault();
        setSaving(true);
        setError('');
        try {
            await (category ? adminExamApi.updateCategory(category.id, { name, slug }) : adminExamApi.createCategory({ name, slug }));
            toast.success(t('exams.categorySaved'));
            onDone();
        } catch (err) {
            setError(t(status(err) === 409 ? 'exams.categorySlugTaken' : status(err) === 400 ? 'exams.wrongCategory' : 'lessons.saveError'));
            setSaving(false);
        }
    };

    return (
        <form onSubmit={save} className="space-y-4 rounded-md border bg-card p-4">
            <div className="grid gap-4 sm:grid-cols-2">
                <div className="grid content-start gap-2">
                    <Label htmlFor="category-name">{t('exams.categoryName')}</Label>
                    <Input id="category-name" value={name} maxLength={100} required autoFocus
                        onChange={e => { setName(e.target.value); if (slugFollows) setSlug(slugify(e.target.value)); }} />
                </div>
                <div className="grid content-start gap-2">
                    <Label htmlFor="category-slug">{t('lessons.slugLabel')}</Label>
                    <Input id="category-slug" value={slug} maxLength={100} required className="font-mono"
                        onChange={e => { setSlugFollows(false); setSlug(e.target.value); }} />
                    <p className="text-xs text-muted-foreground">{t('lessons.slugHelp')}</p>
                </div>
            </div>
            {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
            <div className="flex gap-2">
                <Button type="submit" loading={saving} disabled={saving}>{t('common.save')}</Button>
                <Button type="button" variant="outline" onClick={onCancel}>{t('common.cancel')}</Button>
            </div>
        </form>
    );
}
