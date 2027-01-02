'use client';

import { useRef, useState, type ComponentProps } from 'react';
import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { ArrowLeft, BookOpen, Copy, ExternalLink, GitCompare, Languages, MessageSquare } from 'lucide-react';
import { useQueryClient } from '@tanstack/react-query';
import { Link, useRouter } from '@/navigation';
import { adminProblemDataApi } from '@/lib/adminApi';
import { hasPerm } from '@/lib/permissions';
import { firstPart, isPart, partsOf, type Part } from '@/lib/problemSteps';
import { useAuth } from '@/components/providers/AuthProvider';
import { RowMenu } from '@/components/ui/RowMenu';
import type { AdminProblemDetail } from '@/types';
import { CloneProblemModal } from '../CloneProblemModal';
import ProblemForm, { type ProblemFormActions } from '../ProblemForm';
import { NextStep, PartBar } from './PartBar';
import { PackageNotes } from './PackageNotes';
import { PublishPart } from './PublishPart';
import { SamplePart } from './SamplePart';
import { TestsPart } from './TestsPart';

/** The workspace of a problem: its parts, their state, and one of them at a time. */
export function ProblemFrame({ problem, ...form }: { problem: AdminProblemDetail } & Pick<ComponentProps<typeof ProblemForm>, 'initialData' | 'initialAuthors' | 'initialOptions' | 'onSubmit' | 'isLoading'>) {
    const t = useTranslations('Admin');
    const router = useRouter();
    const { user } = useAuth();
    const queryClient = useQueryClient();
    const code = problem.code;
    const parts = partsOf(problem);

    // The address holds the part, so that Back and a copied link work.
    const asked = useSearchParams().get('part');
    const [first] = useState(() => firstPart(problem));
    const part: Part = isPart(asked) && parts.includes(asked) ? asked : first;
    // A part once opened stays, with what was typed in it.
    const [opened, setOpened] = useState<Part[]>([part]);
    if (!opened.includes(part)) setOpened([...opened, part]);
    const go = (to: Part) => {
        if (to !== part) window.history.pushState(null, '', `?part=${to}`);
        window.scrollTo({ top: 0 });
    };
    const next = parts[parts.indexOf(part) + 1];

    const [dirty, setDirty] = useState(false);
    const actions = useRef<ProblemFormActions>(null);
    const [cloning, setCloning] = useState(false);
    // Pages that need a permission of site staff are left out.
    const limited = !!(problem.draft_only || problem.organization_only);
    const page = (name: string) => `/admin/problems/${code}/${name}`;

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                <Link
                    href={problem.draft_only ? '/suggest/mine' : problem.organization_only ? `/organization/${problem.organization_ids[0]}` : '/admin/problems'}
                    aria-label={t('common.back')}
                    className="inline-flex min-h-10 min-w-10 items-center justify-center rounded-xl transition-colors hover:bg-muted"
                >
                    <ArrowLeft size={20} />
                </Link>
                <div className="min-w-0 flex-1 basis-52">
                    <h1 className="text-2xl font-bold leading-tight [overflow-wrap:anywhere]">{problem.name}</h1>
                    <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                        <span className="font-mono [overflow-wrap:anywhere]">{code}</span>
                        <span className={`rounded px-1.5 py-0.5 text-xs font-medium ${problem.is_public ? 'bg-success/10 text-success' : 'bg-muted text-foreground'}`}>
                            {t(`problemSteps.states.${problem.is_public ? 'public' : 'hidden'}`)}
                        </span>
                    </p>
                </div>
                <Link href={`/problem/${code}`} className="inline-flex min-h-10 items-center gap-2 rounded-lg border px-3 text-sm font-medium transition-colors hover:bg-muted">
                    <ExternalLink size={16} aria-hidden />{t('problemSteps.view')}
                </Link>
                {!limited && (
                    <RowMenu
                        text
                        label={t('problemSteps.more')}
                        items={[
                            { label: t('problems.clarificationsLink'), Icon: MessageSquare, href: page('clarifications') },
                            { label: t('problems.editorialLink'), Icon: BookOpen, href: page('editorial') },
                            { label: t('problems.translationsLink'), Icon: Languages, href: page('translations') },
                            { label: t('problems.diffLink'), Icon: GitCompare, href: page('diff') },
                            { label: t('problems.cloneModalTitle'), Icon: Copy, onSelect: () => setCloning(true) },
                        ]}
                    />
                )}
            </div>

            <PackageNotes code={code} />
            <PartBar problem={problem} part={part} onPart={go} />
            {part !== 'publish' && <NextStep problem={problem} part={part} onPart={go} />}

            <ProblemForm
                {...form}
                actions={actions}
                part={part}
                onPart={go}
                onContinue={!problem.is_public && next ? () => go(next) : undefined}
                onDirty={setDirty}
                isPublic={problem.is_public}
                draftOnly={problem.draft_only}
                organizationOnly={problem.organization_only}
                onPdf={async file => {
                    const { pdf_url } = (await adminProblemDataApi.uploadPdf(code, file)).data;
                    void queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code] });
                    return pdf_url;
                }}
                pdfUrl={problem.pdf_url}
            >
                {opened.includes('tests') && (
                    <div hidden={part !== 'tests'}><TestsPart problem={problem} canManageByHand={!limited && hasPerm(user, 'judge.change_manually_managed')} /></div>
                )}
                {opened.includes('sample') && <div hidden={part !== 'sample'} className="space-y-4"><SamplePart problem={problem} onPart={go} /></div>}
                {part === 'publish' && (
                    <PublishPart
                        problem={problem}
                        dirty={dirty}
                        onPart={go}
                        onSave={async () => await actions.current?.save() ?? false}
                        onTimeLimit={(seconds, language) => { actions.current?.setTimeLimit(seconds, language); go('settings'); }}
                    />
                )}
            </ProblemForm>

            {!limited && (
                <CloneProblemModal
                    open={cloning}
                    onOpenChange={setCloning}
                    problemCode={code}
                    problemName={problem.name}
                    onSuccess={copy => router.push(`/admin/problems/${copy.code}/edit`)}
                />
            )}
        </div>
    );
}
