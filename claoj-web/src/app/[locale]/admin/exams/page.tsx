'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { Pencil, Plus, ScrollText, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Select } from '@/components/ui/Select';
import { adminExamApi, type AdminExamRow } from '@/lib/exams';
import { slugify } from '@/lib/lessons';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

const PAGE_SIZE = 50;

export default function AdminExamsPage() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const canPublish = hasPerm(useAuth().user, 'judge.publish_exam');
    const [search, setSearch] = useState('');
    const [show, setShow] = useState<'all' | 'draft' | 'live' | 'noCount'>('all');
    const [page, setPage] = useState(1);
    const { data, error, refetch } = useQuery({
        queryKey: ['admin-exams'],
        queryFn: async () => (await adminExamApi.list()).data,
        staleTime: 0,
    });

    const categories = new Map(data?.categories.map(c => [c.id, c.name]));
    const words = slugify(search).split('-').filter(Boolean);
    const rows = (data?.data ?? []).filter(e => {
        if (show === 'draft' ? e.is_public : show === 'live' ? !e.is_public : show === 'noCount' && e.original_count !== null) return false;
        const text = slugify(`${e.name} ${categories.get(e.category_id)} ${e.year} ${e.place}`);
        return words.every(w => text.includes(w));
    });
    const lastPage = Math.max(1, Math.ceil(rows.length / PAGE_SIZE));
    const shown = Math.min(page, lastPage);

    const remove = async (exam: AdminExamRow) => {
        const ok = await confirm(t('exams.deleteConfirm', { title: exam.name }), { variant: 'danger', confirmText: t('common.delete') });
        if (!ok) return;
        try {
            await adminExamApi.remove(exam.id);
            toast.success(t('exams.deleted'));
        } catch {
            toast.error(t('lessons.actionError'));
        }
        refetch();
    };

    const linkButton = 'inline-flex h-11 items-center gap-2 rounded-md border bg-card px-4 text-sm font-medium hover:bg-muted sm:h-9';

    return (
        <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <h1 className="flex items-center gap-3 text-3xl font-bold">
                        <ScrollText className="text-primary" size={30} />
                        {t('exams.title')}
                    </h1>
                    <p className="mt-1 text-muted-foreground">{t('exams.subtitle')}</p>
                </div>
                <div className="flex flex-wrap gap-2">
                    <Link href="/admin/exams/suggestions" className={linkButton}>{t('exams.suggestions')}</Link>
                    {canPublish && <Link href="/admin/exams/categories" className={linkButton}>{t('exams.categories')}</Link>}
                    <Link href="/admin/exams/new"
                        className="inline-flex h-11 items-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground hover:bg-primary/90 sm:h-9">
                        <Plus className="h-4 w-4" />
                        {t('exams.new')}
                    </Link>
                </div>
            </div>

            <div className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_16rem]">
                <Input type="search" value={search} aria-label={t('exams.search')} placeholder={t('exams.search')}
                    onChange={e => { setSearch(e.target.value); setPage(1); }} />
                <Select aria-label={t('exams.show')} value={show} onChange={e => { setShow(e.target.value as typeof show); setPage(1); }}>
                    <option value="all">{t('exams.showAll')}</option>
                    <option value="draft">{t('exams.showDrafts')}</option>
                    <option value="live">{t('exams.showLive')}</option>
                    <option value="noCount">{t('exams.showNoCount')}</option>
                </Select>
            </div>

            {error && <ErrorState message={t('exams.loadError')} onRetry={() => refetch()} />}
            {!data ? (
                !error && <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : rows.length === 0 ? (
                <p className="text-muted-foreground">{t(data.data.length ? 'exams.noMatch' : 'exams.empty')}</p>
            ) : (
                <>
                    <ul className="divide-y rounded-md border bg-card">
                        {rows.slice((shown - 1) * PAGE_SIZE, shown * PAGE_SIZE).map(e => (
                            <li key={e.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
                                <span className="min-w-48 flex-1">
                                    <span className="block font-medium [overflow-wrap:anywhere]">{e.name}</span>
                                    <span className="text-sm text-muted-foreground">
                                        {[categories.get(e.category_id), e.place, e.year,
                                            t(e.original_count === null ? 'exams.countNoOriginal' : 'exams.countOf', { count: e.problem_count, total: e.original_count ?? 0 }),
                                        ].filter(Boolean).join(' · ')}
                                    </span>
                                </span>
                                <Badge variant={e.is_public ? 'success' : 'secondary'}>{t(e.is_public ? 'lessons.live' : 'lessons.draft')}</Badge>
                                <span className="flex">
                                    <Link href={`/admin/exams/${e.id}`} aria-label={t('lessons.editNamed', { title: e.name })}
                                        className="inline-flex h-11 w-11 items-center justify-center rounded-md hover:bg-accent sm:h-9 sm:w-9">
                                        <Pencil className="h-4 w-4" />
                                    </Link>
                                    {canPublish && (
                                        <Button type="button" variant="ghost" size="icon" className="text-destructive"
                                            aria-label={t('lessons.deleteNamed', { title: e.name })} onClick={() => remove(e)}>
                                            <Trash2 className="h-4 w-4" />
                                        </Button>
                                    )}
                                </span>
                            </li>
                        ))}
                    </ul>
                    {rows.length > PAGE_SIZE && <PaginationBar page={shown} total={rows.length} pageSize={PAGE_SIZE} onPageChange={setPage} />}
                </>
            )}
        </div>
    );
}
