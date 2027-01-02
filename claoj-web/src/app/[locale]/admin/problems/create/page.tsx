'use client';

import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { ArrowLeft, FileArchive, PenLine } from 'lucide-react';
import { adminProblemApi } from '@/lib/adminApi';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';
import ProblemForm from '@/components/admin/ProblemForm';
import { PartHead } from '@/components/admin/problem-steps/Fold';
import { PdfLeft } from '@/components/admin/problem-steps/PdfLeft';
import { PolygonImport } from '@/components/admin/problem-steps/PolygonImport';
import { useCreateProblem } from '@/components/admin/problem-steps/useCreateProblem';
import { useAuth } from '@/components/providers/AuthProvider';

const STARTS = [{ start: 'blank', Icon: PenLine }, { start: 'polygon', Icon: FileArchive }] as const;

export default function CreateProblemPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    const meId = user?.profile?.id;
    // Who can come back to the problem does one part after the other; who cannot, all at once.
    const editor = hasPerm(user, 'judge.edit_own_problem') || hasPerm(user, 'judge.edit_all_problem');
    const asked = useSearchParams().get('start');
    const mayImport = editor && hasPerm(user, 'judge.add_problem'); // as the server asks for
    const start = !mayImport ? 'blank' : STARTS.find(s => s.start === asked)?.start;

    const { submit, isPending, left, ...pdf } = useCreateProblem(async data => (await adminProblemApi.create(data)).data.problem.code, editor);

    return (
        <div className="space-y-6">
            <div className="flex items-center gap-3">
                <Link
                    href={start && mayImport ? '/admin/problems/create' : '/admin/problems'}
                    aria-label={t('common.back')}
                    className="inline-flex min-h-10 min-w-10 items-center justify-center rounded-xl transition-colors hover:bg-muted"
                >
                    <ArrowLeft size={20} />
                </Link>
                <h1 className="text-2xl font-bold lg:text-3xl">{t('problems.createTitle')}</h1>
            </div>

            {!start && (
                <ul className="grid gap-4 sm:grid-cols-2">
                    {STARTS.map(({ start, Icon }) => (
                        <li key={start}>
                            <Link href={`/admin/problems/create?start=${start}`} className="flex h-full gap-4 rounded-lg border bg-card p-5 transition-colors hover:border-primary hover:bg-primary/5">
                                <Icon size={28} aria-hidden className="shrink-0 text-primary" />
                                <span>
                                    <span className="block text-lg font-semibold">{t(`problemSteps.start.${start}`)}</span>
                                    <span className="mt-1 block text-sm text-muted-foreground">{t(`problemSteps.start.${start}Hint`)}</span>
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
            {start === 'polygon' && <PolygonImport />}
            {left && <PdfLeft left={left} {...pdf} />}
            {start === 'blank' && !left && <>
                <PartHead title={t('problemSteps.parts.statement')} purpose={t(editor ? 'problems.createSubtitle' : 'problemSteps.createWhole')} />
                {/* The creator starts as an author; picking adds others. Remount once
                    the session has loaded so the default applies. */}
                <ProblemForm
                    part={editor ? 'statement' : undefined}
                    canUploadPdf={editor}
                    canManageByHand={hasPerm(user, 'judge.change_manually_managed')}
                    key={meId ?? 0}
                    initialAuthors={meId && user ? [{ id: meId, label: user.username }] : undefined}
                    onSubmit={submit}
                    isLoading={isPending}
                />
            </>}
        </div>
    );
}
