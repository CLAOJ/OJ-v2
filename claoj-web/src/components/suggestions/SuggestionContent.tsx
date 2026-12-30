'use client';

import dynamic from 'next/dynamic';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import Markdown from '@/components/common/Markdown';
import { formatExamDate } from '@/lib/exams';
import { useLocale } from 'next-intl';
import { suggestionApi, type Material, type OrganizationContent, type ProblemContent, type SuggestionDetail } from '@/lib/suggestions';
import { Link } from '@/navigation';
import { MaterialLink } from './FileField';
import { More } from './form';
import { useLanguages, useProblemTypes } from './ProblemParts';

const PdfStatementViewer = dynamic(() => import('@/components/ui/PdfStatementViewer'), { ssr: false });

function Part({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <div className="space-y-1.5">
            <h3 className="text-sm font-semibold">{title}</h3>
            {children}
        </div>
    );
}

function Text({ children }: { children: string }) {
    return <p className="whitespace-pre-wrap text-sm [overflow-wrap:anywhere]">{children}</p>;
}

const given = (m: Material) => !!(m.file || m.link);

/** What was sent, to be read. */
export function SuggestionContent({ detail }: { detail: SuggestionDetail }) {
    const t = useTranslations('Suggest');
    const locale = useLocale();
    const { problem, exam, organization, right } = detail.content;
    const { data: choices } = useQuery({ queryKey: ['exam-choices'], queryFn: suggestionApi.examChoices, enabled: !!exam?.category_id, staleTime: 300_000 });
    const show = (value: Material) => <MaterialLink value={value} files={detail.files} deleted={detail.files_deleted} />;
    const pdf = (value: Material) => (
        <div className="space-y-2">
            {show(value)}
            {value.file && detail.files[value.file] && <PdfStatementViewer code="statement" path={`/suggestions/file/${value.file}`} fileUrl={suggestionApi.fileUrl(value.file)} />}
        </div>
    );

    if (problem) return <div className="space-y-5"><ProblemView problem={problem} show={show} pdf={pdf} /></div>;
    if (organization) return <OrganizationView organization={organization} show={show} />;
    if (right) return (
        <div className="space-y-5">
            <Part title={t('kinds.organization')}><Link href={`/organization/${right.organization_id}`} className="text-sm font-medium text-primary underline underline-offset-4">{right.name}</Link></Part>
            <Part title={t('fields.reason')}><Text>{right.reason}</Text></Part>
        </div>
    );
    if (!exam) return null;
    return (
        <div className="space-y-5">
            <dl className="grid gap-3 text-sm sm:grid-cols-2">
                <div><dt className="text-muted-foreground">{t('fields.date')}</dt><dd>{formatExamDate(exam.date, locale)}</dd></div>
                <div>
                    <dt className="text-muted-foreground">{t('fields.category')}</dt>
                    <dd>{exam.category_id ? choices?.categories.find(c => c.id === exam.category_id)?.name ?? '…' : t('proposedCategory', { name: exam.category_name ?? '' })}</dd>
                </div>
            </dl>
            <Part title={t('fields.problems')}>
                <ol className="space-y-2">
                    {exam.problems.map((p, i) => (
                        <li key={i}>
                            {p.existing ? (
                                <p className="rounded-md border px-3 py-2.5 text-sm">
                                    {i + 1}. <Link href={`/problem/${p.existing}`} className="font-medium text-primary underline underline-offset-4">{p.existing} — {p.name}</Link>
                                    <span className="text-muted-foreground"> · {t('pointsOf', { points: p.points })} · {t('alreadyHere')}</span>
                                </p>
                            ) : (
                                <More title={`${i + 1}. ${p.name}`} hint={[t('pointsOf', { points: p.points }), p.folder && t('folderOf', { name: p.folder })].filter(Boolean).join(' · ')}>
                                    <ProblemView problem={p} show={show} pdf={pdf} inExam />
                                </More>
                            )}
                        </li>
                    ))}
                </ol>
            </Part>
            {given(exam.tests) && <Part title={t('fields.allTests')}>{show(exam.tests)}</Part>}
            {exam.note && <Part title={t('fields.note')}><Text>{exam.note}</Text></Part>}
            <Part title={t('fields.paper')}>{pdf(exam.paper)}</Part>
        </div>
    );
}

function ProblemView({ problem: p, show, pdf, inExam }: {
    problem: ProblemContent;
    show: (m: Material) => React.ReactNode;
    pdf: (m: Material) => React.ReactNode;
    inExam?: boolean;
}) {
    const t = useTranslations('Suggest');
    const { data: types } = useProblemTypes();
    const { data: languages } = useLanguages();
    const nothing = !p.statement && !given(p.statement_file);
    return (
        <>
            <Part title={t('fields.statement')}>
                {/* Anyone may have written it, so HTML in it stays text. */}
                {p.statement && <div className="rounded-md border p-4"><Markdown safe content={p.statement} /></div>}
                {given(p.statement_file) && pdf(p.statement_file)}
                {nothing && <p className="text-sm text-muted-foreground">{t(inExam ? 'inPaper' : 'inPackage')}</p>}
            </Part>
            {given(p.archive) && <Part title={t('fields.tests')}>{show(p.archive)}</Part>}
            {!!p.types?.length && <Part title={t('fields.types')}><Text>{p.types.map(id => types?.data.find(x => x.id === id)?.full_name ?? '…').join(', ')}</Text></Part>}
            {p.solution && <Part title={t('fields.solution')}><Text>{p.solution}</Text></Part>}
            {p.code && (
                <Part title={`${t('fields.code')}${p.language ? ` (${languages?.find(l => l.key === p.language)?.name ?? p.language})` : ''}`}>
                    <pre className="max-h-96 overflow-auto rounded-md border bg-muted/40 p-3 text-sm"><code>{p.code}</code></pre>
                </Part>
            )}
            {p.note && <Part title={t('fields.note')}><Text>{p.note}</Text></Part>}
        </>
    );
}

function OrganizationView({ organization: o, show }: { organization: OrganizationContent; show: (m: Material) => React.ReactNode }) {
    const t = useTranslations('Suggest');
    return (
        <div className="space-y-5">
            <div className="flex items-center gap-4">
                <OrganizationLogo logo={o.logo} name={o.name} />
                <div className="min-w-0">
                    <p className="font-semibold [overflow-wrap:anywhere]">{o.name}</p>
                    <p className="font-mono text-sm text-muted-foreground [overflow-wrap:anywhere]">{o.slug}</p>
                </div>
            </div>
            <Part title={t('fields.about')}><div className="rounded-md border p-4"><Markdown safe content={o.about} /></div></Part>
            <Part title={t('fields.purpose')}><Text>{o.purpose}</Text></Part>
            <Part title={t('fields.ownProblems')}><Text>{t(o.problems ? 'ownProblemsYes' : 'ownProblemsNo')}</Text></Part>
            <Part title={t('review.proof')}>{o.proof ? show({ file: o.proof }) : <p className="text-sm text-muted-foreground">{t('noProof')}</p>}</Part>
        </div>
    );
}

export function OrganizationLogo({ logo, name, className = 'size-16' }: { logo?: string; name: string; className?: string }) {
    return logo ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={logo} alt="" className={`${className} shrink-0 rounded-md bg-muted object-cover`} />
    ) : (
        <span aria-hidden className={`${className} flex shrink-0 items-center justify-center rounded-md bg-muted text-2xl font-semibold text-primary`}>{name.trim()[0]?.toUpperCase() ?? '?'}</span>
    );
}
